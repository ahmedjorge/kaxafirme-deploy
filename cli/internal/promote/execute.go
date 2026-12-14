package promote

import (
	"bytes"
	"context"
	"fmt"
	"io"
	"os"
	"os/exec"
	"strings"
	"sync"
	"sync/atomic"
	"time"
)

// withOut runs fn with every log line going to w (the Bash step functions redirect their logs to stderr).
func (c *Ctx) withOut(w io.Writer, fn func()) {
	prev, prevLogger := c.Out, c.logger
	c.Out, c.logger = w, logger{out: w}
	defer func() { c.Out, c.logger = prev, prevLogger }()
	fn()
}

// runTimeout runs a command that is killed after d, returning combined output and the exit code (124 on timeout).
func (c *Ctx) runTimeout(d time.Duration, name string, args ...string) (string, int) {
	ctx, cancel := context.WithTimeout(context.Background(), d)
	defer cancel()
	cmd := exec.CommandContext(ctx, name, args...)
	cmd.Dir, cmd.Env = c.Dir, c.Environ()
	out, err := cmd.CombinedOutput()
	if ctx.Err() == context.DeadlineExceeded {
		return string(out), 124
	}
	return string(out), exitCodeOf(err)
}

// CreateRemoteAlias creates a registry alias with retries and backoff (create_remote_alias).
func (c *Ctx) CreateRemoteAlias(src, dest string, maxAttempts int, wait time.Duration) bool {
	return c.CreateRemoteAliases(src, []string{dest}, maxAttempts, wait)
}

// CreateRemoteAliases gives src several names in one registry round trip: one manifest read, one write per tag.
func (c *Ctx) CreateRemoteAliases(src string, dests []string, maxAttempts int, wait time.Duration) bool {
	for _, d := range dests {
		c.Info("Creating alias: %s -> %s", src, d)
	}
	tagArgs := []string{"buildx", "imagetools", "create"}
	for _, d := range dests {
		tagArgs = append(tagArgs, "--tag", d)
	}
	tagArgs = append(tagArgs, src)
	attempt, result, rateLimited := 0, 1, false
	for attempt < maxAttempts && result != 0 {
		if attempt > 0 {
			c.Info("Retrying in %ds (attempt %d/%d)...", int(wait.Seconds()), attempt, maxAttempts)
			for i := 0; i < int(wait.Seconds()); i++ {
				fmt.Fprint(c.Out, ".")
				c.sleep(time.Second)
			}
			c.Println("")
			wait *= 2
			if wait > 60*time.Second {
				wait = 60 * time.Second
			}
		}
		c.Throttle()
		var out string
		out, result = c.runTimeout(60*time.Second, "docker", c.dockerArgs(tagArgs...)...)
		attempt++
		if result == 0 {
			break
		}
		switch {
		case strings.Contains(out, "429") || strings.Contains(out, "Too Many Requests") || strings.Contains(out, "rate limit"):
			rateLimited = true
			c.Warn("Rate limit hit - waiting longer...")
			wait += 30 * time.Second
			if wait > 120*time.Second {
				wait = 120 * time.Second
			}
		case result == 124:
			c.Warn("Command timed out after 60s")
		default:
			if attempt == 1 && out != "" {
				c.Info("Error: %s", strings.TrimRight(out, "\n"))
			}
		}
	}
	if result == 0 && rateLimited {
		c.sleep(2 * time.Second)
	}
	return result == 0
}

func (c *Ctx) appendReport(line string) {
	f, err := os.OpenFile(c.reportFile(), os.O_APPEND|os.O_CREATE|os.O_WRONLY, 0o644)
	if err == nil {
		fmt.Fprintln(f, line)
		f.Close()
	}
}

func (c *Ctx) startReport(title string) {
	_ = os.WriteFile(c.reportFile(), []byte(fmt.Sprintf("%s - %s\n-------------------------------------------\n", title, time.Now().Format("Mon Jan _2 15:04:05 MST 2006"))), 0o644)
}

func (c *Ctx) printReport() {
	c.appendReport("-------------------------------------------")
	if b, err := os.ReadFile(c.reportFile()); err == nil {
		fmt.Fprint(c.Out, string(b))
	}
	_ = os.Remove(planFile())
}

// authDelay spaces registry calls in a paced run (see paced); an authenticated run does not wait.
func (c *Ctx) authDelay(unauth, auth time.Duration) {
	if !c.paced() {
		return
	}
	if c.CheckDockerAuth() == "unauthenticated" {
		c.sleep(unauth)
	} else {
		c.sleep(auth)
	}
}

// ExecutePromotionStep promotes every planned service from one stage to the next; it returns the successes and failures.
func (c *Ctx) ExecutePromotionStep(from, to, fromVersion, toVersion, targets string) (success, failure int) {
	c.withOut(c.Err, func() {
		c.Step("Promoting", from+" -> "+to)
		entries := c.GeneratePlan(from, to, fromVersion, toVersion, targets)
		if len(entries) == 0 {
			c.Warn("No services to promote from %s to %s", from, to)
			return
		}
		c.startReport("Promotion Report")
		// Each service is two registry aliases (versioned and latest) that copy no layers: they run side by
		// side. The report keeps the plan order whatever the order they finish in.
		names := make([]string, len(entries))
		for i, e := range entries {
			names[i] = e.Service
		}
		report := make([][]string, len(entries))
		var first atomic.Bool
		first.Store(true)
		done := c.eachService(c.registryJobs(), names, func(sub *Ctx, i int) bool {
			e := entries[i]
			sub.Info("Processing %s...", e.Service)
			if !first.CompareAndSwap(true, false) {
				sub.authDelay(3*time.Second, time.Second)
			}
			srcLatest, destLatest := LatestImageName(e.Src), LatestImageName(e.Dest)
			// For a release just published the two tags carry the same image: one call writes both.
			if sub.latestFollowsSource && srcLatest != e.Src && destLatest != e.Dest &&
				sub.CreateRemoteAliases(e.Src, []string{e.Dest, destLatest}, 20, 5*time.Second) {
				report[i] = append(report[i],
					fmt.Sprintf("[SUCCESS] %s: %s -> %s", e.Service, e.Src, e.Dest),
					fmt.Sprintf("[SUCCESS] %s (latest): %s -> %s", e.Service, e.Src, destLatest))
				sub.Success("%s promoted successfully (versioned + latest)", e.Service)
				return true
			}
			if !sub.CreateRemoteAlias(e.Src, e.Dest, 20, 5*time.Second) {
				report[i] = append(report[i], fmt.Sprintf("[FAILURE] %s: %s -> %s", e.Service, e.Src, e.Dest))
				sub.Error("%s promotion failed", e.Service)
				return false
			}
			report[i] = append(report[i], fmt.Sprintf("[SUCCESS] %s: %s -> %s", e.Service, e.Src, e.Dest))
			sub.Success("%s promoted successfully (versioned)", e.Service)
			sub.authDelay(2*time.Second, time.Second)
			sub.Info("Promoting latest tag for %s...", e.Service)
			if sub.CreateRemoteAlias(srcLatest, destLatest, 20, 5*time.Second) {
				report[i] = append(report[i], fmt.Sprintf("[SUCCESS] %s (latest): %s -> %s", e.Service, srcLatest, destLatest))
				sub.Success("%s latest promoted successfully", e.Service)
			} else {
				report[i] = append(report[i], fmt.Sprintf("[WARNING] %s (latest): Failed to promote %s -> %s", e.Service, srcLatest, destLatest))
				sub.Warn("%s latest promotion failed (non-critical)", e.Service)
			}
			return true
		})
		for i, ok := range done {
			for _, line := range report[i] {
				c.appendReport(line)
			}
			if ok {
				success++
			} else {
				failure++
			}
		}
		c.printReport()
		c.Success("Promotion %s -> %s completed", from, to)
	})
	return
}

// ExecutePromotionChain promotes through every stage between from and to; it returns the number of failures.
func (c *Ctx) ExecutePromotionChain(from, to, fromVersion, toVersion, targets string) int {
	chain := c.BuildPromotionChain(from, to)
	if len(chain) == 0 {
		c.Error("Could not build promotion chain from %s to %s", from, to)
		c.Exit(1)
	}
	c.Header("Chain Promotion")
	c.Info("From: %s", from)
	c.Info("To: %s", to)
	if fromVersion != "" {
		c.Info("Source version: %s", fromVersion)
	}
	if toVersion != "" {
		c.Info("Target version: %s", toVersion)
	}
	var summary []string
	total, okTotal, failTotal := 0, 0, 0
	for i, current := range chain {
		next := c.NextStage(current)
		if next == "" {
			break
		}
		s, f := c.ExecutePromotionStep(current, next, fromVersion, toVersion, targets)
		total += s + f
		okTotal += s
		failTotal += f
		summary = append(summary, fmt.Sprintf("%s -> %s: %d SUCCESS, %d FAILURE", current, next, s, f))
		if i < len(chain)-1 {
			if c.CheckDockerAuth() == "unauthenticated" {
				c.Info("Waiting 30s before next stage (unauthenticated - rate limit protection)...")
				c.sleep(30 * time.Second)
			} else if c.paced() {
				c.Info("Waiting 15s before next stage promotion...")
				c.sleep(15 * time.Second)
			}
		}
	}
	c.Header("Chain Promotion Summary")
	c.Info("From: %s", from)
	c.Info("To: %s", to)
	c.Println(rule)
	c.Println("📈 Statistics:")
	c.Println(fmt.Sprintf("   Total promotions: %d", total))
	c.Println(fmt.Sprintf("   ✅ Successes: %d", okTotal))
	c.Println(fmt.Sprintf("   ❌ Failures: %d", failTotal))
	c.Println(rule)
	c.Println("📋 Step Details:")
	for _, l := range summary {
		c.Println("   " + l)
	}
	c.Println(rule)
	c.Success("Chain promotion completed: %s -> %s", from, to)
	return failTotal
}

// ExecuteDowngrade copies the images of one stage back to another (execute_downgrade).
func (c *Ctx) ExecuteDowngrade(from, to, fromVersion, toVersion string) {
	if fromVersion == "" {
		fromVersion = c.VersionOr("v1.0.0")
	}
	if toVersion == "" {
		toVersion = c.VersionOr("v1.0.0")
	}
	c.Info("Downgrade: %s -> %s", from, to)
	c.Info("From version: %s", fromVersion)
	c.Info("To version: %s", toVersion)
	entries := c.GeneratePlan(from, to, fromVersion, toVersion, "")
	if len(entries) == 0 {
		c.Error("No services to downgrade")
		c.Exit(1)
	}
	c.startReport("Downgrade Report")
	for _, e := range entries {
		c.Info("Processing %s...", e.Service)
		if !c.ImageExistsRemote(e.Src) {
			c.Error("Source image does not exist remotely: %s", e.Src)
			c.appendReport(fmt.Sprintf("[FAILURE] %s: Source image not found remotely - %s", e.Service, e.Src))
			continue
		}
		if _, code := c.runTimeout(60*time.Second, "docker", c.dockerArgs("buildx", "imagetools", "create", "--tag", e.Dest, e.Src)...); code == 0 {
			c.appendReport(fmt.Sprintf("[SUCCESS] %s: %s -> %s", e.Service, e.Src, e.Dest))
			c.Success("%s downgraded successfully (versioned)", e.Service)
			srcLatest, destLatest := LatestImageName(e.Src), LatestImageName(e.Dest)
			c.Info("Downgrading latest tag for %s...", e.Service)
			if _, code := c.runTimeout(60*time.Second, "docker", c.dockerArgs("buildx", "imagetools", "create", "--tag", destLatest, srcLatest)...); code == 0 {
				c.appendReport(fmt.Sprintf("[SUCCESS] %s (latest): %s -> %s", e.Service, srcLatest, destLatest))
				c.Success("%s latest downgraded successfully", e.Service)
			} else {
				c.appendReport(fmt.Sprintf("[WARNING] %s (latest): Failed to downgrade %s -> %s", e.Service, srcLatest, destLatest))
				c.Warn("%s latest downgrade failed (non-critical)", e.Service)
			}
		} else {
			c.appendReport(fmt.Sprintf("[FAILURE] %s: %s -> %s", e.Service, e.Src, e.Dest))
			c.Error("%s downgrade failed", e.Service)
		}
	}
	c.printReport()
}

// BuildServiceWithRetry builds one service, retrying up to maxAttempts times (build_service_with_retry). Only a
// failure that looks like network or registry trouble is repeated: a compile or Dockerfile error fails the
// same way every time and aborts at once.
func (c *Ctx) BuildServiceWithRetry(service string, maxAttempts int) bool {
	c.Info("Building service: %s", service)
	dockerfile := c.lookup("DOCKERFILE")
	if dockerfile == "" {
		dockerfile = "Dockerfile"
	}
	for attempt := 1; attempt <= maxAttempts; attempt++ {
		c.Info("Attempt %d of %d...", attempt, maxAttempts)
		args := append(c.ComposeArgs(), "build", "--build-arg", "BUILD_VERSION="+c.Version(), service)
		tail := newTailWriter(c.Out, 64<<10)
		cmd := c.Cmd("docker", args...)
		cmd.Env = c.Environ("DOCKERFILE=" + dockerfile)
		cmd.Stdout, cmd.Stderr = tail, tail
		if exitCodeOf(cmd.Run()) == 0 {
			c.Success("Build successful on attempt %d", attempt)
			return true
		}
		if !c.transientBuildFailure(tail.String()) {
			c.Error("Build of '%s' failed with an error that a retry will not fix (not a network or registry failure). Set PROMOTE_BUILD_RETRY_ALL=1 to retry every failure.", service)
			return false
		}
		if attempt == maxAttempts {
			break
		}
		c.Warn("Build failed on attempt %d (network or registry failure). Retrying in 10 seconds...", attempt)
		for i := 10; i >= 1; i-- {
			fmt.Fprintf(c.Out, "%d... ", i)
			c.sleep(time.Second)
		}
		c.Println("")
	}
	c.Error("Failed after %d attempts for service '%s'", maxAttempts, service)
	return false
}

// BuildServicesParallel builds services with at most jobs at once. Unlike the Bash, which kept every job's log
// and replayed it at the end (so a long build looked frozen), the output is streamed live, one prefixed line at a
// time, and a heartbeat line is printed for a service that has been silent for a while.
func (c *Ctx) BuildServicesParallel(jobs, maxAttempts int, services []string) bool {
	if jobs <= 1 || len(services) <= 1 {
		for _, s := range services {
			if !c.buildOne(c, s, maxAttempts) {
				return false
			}
		}
		return true
	}
	c.Info("Building %d services with up to %d in parallel", len(services), jobs)
	out := &syncWriter{w: c.Out}
	results := make([]bool, len(services))
	sem := make(chan struct{}, jobs)
	var wg sync.WaitGroup
	for i, s := range services {
		wg.Add(1)
		sem <- struct{}{}
		go func(i int, s string) {
			defer wg.Done()
			defer func() { <-sem }()
			sub := *c
			w := newPrefixWriter(out, "["+s+"] ")
			sub.Out, sub.Err, sub.logger = w, w, logger{out: w}
			stop := make(chan struct{})
			go heartbeat(out, w, s, buildHeartbeat, stop)
			results[i] = c.buildOne(&sub, s, maxAttempts)
			close(stop)
			w.Flush()
		}(i, s)
	}
	wg.Wait()
	ok := true
	for i, s := range services {
		if !results[i] {
			ok = false
			c.Error("Build failed: %s", s)
		}
	}
	return ok
}

// buildOne builds one service, records how long it took and hands the built service to builtHook (publish next
// uses it to push the image while the others are still building).
func (c *Ctx) buildOne(sub *Ctx, service string, maxAttempts int) bool {
	done := c.timed("build " + service)
	ok := sub.BuildServiceWithRetry(service, maxAttempts)
	done()
	if ok && c.builtHook != nil {
		c.builtHook(sub, service)
	}
	return ok
}

// buildHeartbeat is how long a parallel build may stay silent before a "still building" line is printed.
var buildHeartbeat = 30 * time.Second

// syncWriter serialises writes from several goroutines.
type syncWriter struct {
	mu sync.Mutex
	w  io.Writer
}

func (s *syncWriter) Write(p []byte) (int, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.w.Write(p)
}

// prefixWriter writes every complete line with a prefix and remembers when it last wrote.
type prefixWriter struct {
	mu     sync.Mutex
	out    io.Writer
	prefix string
	buf    []byte
	last   time.Time
	start  time.Time
}

func newPrefixWriter(out io.Writer, prefix string) *prefixWriter {
	now := time.Now()
	return &prefixWriter{out: out, prefix: prefix, last: now, start: now}
}

func (p *prefixWriter) Write(b []byte) (int, error) {
	p.mu.Lock()
	defer p.mu.Unlock()
	p.last = time.Now()
	p.buf = append(p.buf, b...)
	for {
		i := bytes.IndexByte(p.buf, '\n')
		if i < 0 {
			break
		}
		line := strings.TrimRight(string(p.buf[:i]), "\r")
		p.buf = p.buf[i+1:]
		if line == "" {
			continue
		}
		fmt.Fprintf(p.out, "%s%s\n", p.prefix, line)
	}
	return len(b), nil
}

// Flush writes a trailing partial line.
func (p *prefixWriter) Flush() {
	p.mu.Lock()
	defer p.mu.Unlock()
	if len(p.buf) > 0 {
		fmt.Fprintf(p.out, "%s%s\n", p.prefix, strings.TrimRight(string(p.buf), "\r"))
		p.buf = nil
	}
}

func (p *prefixWriter) silentFor() (time.Duration, time.Duration) {
	p.mu.Lock()
	defer p.mu.Unlock()
	return time.Since(p.last), time.Since(p.start)
}

// heartbeat prints a line while a build produces no output, so a long step never looks like a hang.
func heartbeat(out io.Writer, w *prefixWriter, service string, every time.Duration, stop <-chan struct{}) {
	t := time.NewTicker(every)
	defer t.Stop()
	for {
		select {
		case <-stop:
			return
		case <-t.C:
			if quiet, total := w.silentFor(); quiet >= every {
				fmt.Fprintf(out, "[%s] ⏳ still building (%s elapsed, no output for %s)\n", service, total.Round(time.Second), quiet.Round(time.Second))
			}
		}
	}
}
