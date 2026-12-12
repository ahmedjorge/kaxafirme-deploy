package promote

import (
	"context"
	"fmt"
	"io"
	"os"
	"os/exec"
	"strings"
	"sync"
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
	c.Info("Creating alias: %s -> %s", src, dest)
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
		out, result = c.runTimeout(60*time.Second, "docker", c.dockerArgs("buildx", "imagetools", "create", "--tag", dest, src)...)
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

func (c *Ctx) authDelay(unauth, auth time.Duration) {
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
		for n, e := range entries {
			c.Info("Processing %s...", e.Service)
			if n > 0 {
				c.authDelay(3*time.Second, time.Second)
			}
			if c.CreateRemoteAlias(e.Src, e.Dest, 20, 5*time.Second) {
				c.appendReport(fmt.Sprintf("[SUCCESS] %s: %s -> %s", e.Service, e.Src, e.Dest))
				c.Success("%s promoted successfully (versioned)", e.Service)
				success++
				c.authDelay(2*time.Second, time.Second)
				srcLatest, destLatest := LatestImageName(e.Src), LatestImageName(e.Dest)
				c.Info("Promoting latest tag for %s...", e.Service)
				if c.CreateRemoteAlias(srcLatest, destLatest, 20, 5*time.Second) {
					c.appendReport(fmt.Sprintf("[SUCCESS] %s (latest): %s -> %s", e.Service, srcLatest, destLatest))
					c.Success("%s latest promoted successfully", e.Service)
				} else {
					c.appendReport(fmt.Sprintf("[WARNING] %s (latest): Failed to promote %s -> %s", e.Service, srcLatest, destLatest))
					c.Warn("%s latest promotion failed (non-critical)", e.Service)
				}
			} else {
				c.appendReport(fmt.Sprintf("[FAILURE] %s: %s -> %s", e.Service, e.Src, e.Dest))
				c.Error("%s promotion failed", e.Service)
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
			} else {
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

// BuildServiceWithRetry builds one service, retrying up to maxAttempts times (build_service_with_retry).
func (c *Ctx) BuildServiceWithRetry(service string, maxAttempts int) bool {
	c.Info("Building service: %s", service)
	dockerfile := c.lookup("DOCKERFILE")
	if dockerfile == "" {
		dockerfile = "Dockerfile"
	}
	for attempt := 1; attempt <= maxAttempts; attempt++ {
		c.Info("Attempt %d of %d...", attempt, maxAttempts)
		args := append(c.ComposeArgs(), "build", "--build-arg", "BUILD_VERSION="+c.Version(), service)
		if c.RunEnv([]string{"DOCKERFILE=" + dockerfile}, "docker", args...) == 0 {
			c.Success("Build successful on attempt %d", attempt)
			return true
		}
		c.Warn("Build failed on attempt %d. Retrying in 10 seconds...", attempt)
		for i := 10; i >= 1; i-- {
			fmt.Fprintf(c.Out, "%d... ", i)
			c.sleep(time.Second)
		}
		c.Println("")
	}
	c.Error("Failed after %d attempts for service '%s'", maxAttempts, service)
	return false
}

// BuildServicesParallel builds services with at most jobs at once; each job's log is replayed in order.
func (c *Ctx) BuildServicesParallel(jobs, maxAttempts int, services []string) bool {
	if jobs <= 1 || len(services) <= 1 {
		for _, s := range services {
			if !c.BuildServiceWithRetry(s, maxAttempts) {
				return false
			}
		}
		return true
	}
	c.Info("Building %d services with up to %d in parallel", len(services), jobs)
	type result struct {
		log strings.Builder
		ok  bool
	}
	results := make([]*result, len(services))
	sem := make(chan struct{}, jobs)
	var wg sync.WaitGroup
	for i, s := range services {
		results[i] = &result{}
		wg.Add(1)
		sem <- struct{}{}
		go func(i int, s string) {
			defer wg.Done()
			defer func() { <-sem }()
			sub := *c
			w := &lockedBuilder{b: &results[i].log}
			sub.Out, sub.Err, sub.logger = w, w, logger{out: w}
			results[i].ok = sub.BuildServiceWithRetry(s, maxAttempts)
		}(i, s)
	}
	wg.Wait()
	ok := true
	for i, s := range services {
		if !results[i].ok {
			ok = false
			c.Error("Build failed: %s", s)
		}
		fmt.Fprint(c.Out, results[i].log.String())
	}
	return ok
}

type lockedBuilder struct {
	mu sync.Mutex
	b  *strings.Builder
}

func (l *lockedBuilder) Write(p []byte) (int, error) {
	l.mu.Lock()
	defer l.mu.Unlock()
	return l.b.Write(p)
}
