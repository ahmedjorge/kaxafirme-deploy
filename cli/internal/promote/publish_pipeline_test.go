package promote

import (
	"bytes"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"testing"
)

func TestTransientBuildFailureOnlyMatchesNetworkTrouble(t *testing.T) {
	c := NewCtx(t.TempDir(), "", func(string) string { return "" }, nil, &bytes.Buffer{}, &bytes.Buffer{})
	for _, out := range []string{
		"npm error code ECONNRESET\nnpm error network aborted",
		"failed to do request: Head \"https://registry-1.docker.io/v2/\": dial tcp: i/o timeout",
		"error pulling image configuration: toomanyrequests: You have reached your pull rate limit",
		"received unexpected HTTP status: 503 Service Unavailable",
	} {
		if !c.transientBuildFailure(out) {
			t.Errorf("must retry: %q", out)
		}
	}
	for _, out := range []string{
		"src/app.ts(10,5): error TS2322: Type 'string' is not assignable to type 'number'.",
		"failed to solve: dockerfile parse error on line 3: unknown instruction: RUNN",
		"COPY failed: file not found in build context",
		"network wnet declared as external, but could not be found",
		"",
	} {
		if c.transientBuildFailure(out) {
			t.Errorf("must not retry: %q", out)
		}
	}
	c.Setenv("PROMOTE_BUILD_RETRY_ALL", "1")
	if !c.transientBuildFailure("error TS2322") {
		t.Error("PROMOTE_BUILD_RETRY_ALL=1 must retry every failure")
	}
}

func TestTailWriterKeepsTheEndAndForwardsEverything(t *testing.T) {
	var out bytes.Buffer
	w := newTailWriter(&out, 5)
	w.Write([]byte("abc"))
	w.Write([]byte("defgh"))
	if w.String() != "defgh" || out.String() != "abcdefgh" {
		t.Fatalf("tail %q forwarded %q", w.String(), out.String())
	}
}

const fakeDocker = `#!/bin/sh
echo "$@" >> "$FAKE_LOG"
case "$*" in
  *"config --format json"*)
    printf '{"services":{"backend":{"image":"hub/private:flowkey-backend-%s-%s","build":{"context":"."}},"frontend":{"image":"hub/private:flowkey-frontend-%s-%s","build":{"context":"."}}}}' "$STAGE" "$VERSION" "$STAGE" "$VERSION" ;;
  *" config"*) ;;
  *" build "*)
    for last; do :; done
    echo "BUILD-START $last" >> "$FAKE_LOG"
    if [ -n "$FAKE_BUILD_ERROR" ]; then echo "$FAKE_BUILD_ERROR"; echo "BUILD-END $last" >> "$FAKE_LOG"; exit 1; fi
    [ "$last" = backend ] && sleep 1 || sleep 0.1
    echo "BUILD-END $last" >> "$FAKE_LOG" ;;
  *"info"*) echo "Username: tester" ;;
esac
exit 0
`

func fakeDockerEnv(t *testing.T) (dir, logFile string) {
	t.Helper()
	bin := t.TempDir()
	if err := os.WriteFile(filepath.Join(bin, "docker"), []byte(fakeDocker), 0o755); err != nil {
		t.Fatal(err)
	}
	dir = t.TempDir()
	if err := os.WriteFile(filepath.Join(dir, "config.json"), []byte(`{"auths":{"https://index.docker.io/v1/":{"auth":"dGVzdDp0ZXN0"}}}`), 0600); err != nil {
		t.Fatal(err)
	}
	logFile = filepath.Join(dir, "calls.log")
	t.Setenv("PATH", bin+string(os.PathListSeparator)+os.Getenv("PATH"))
	t.Setenv("FAKE_LOG", logFile)
	t.Setenv("KXF_NO_SLEEP", "1")
	t.Setenv("PROMOTE_FANOUT_SKIP_VERSION_INCREMENT", "1") // no VERSION commit: the test needs no git repository
	t.Setenv("PROMOTE_DOCKER_CONFIG", dir)
	t.Setenv("DOCKER_HOST", "")
	if err := os.WriteFile(filepath.Join(dir, "VERSION"), []byte("v1.0.0\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	return dir, logFile
}

// lockedBuffer is a bytes.Buffer that several goroutines may write to, as they do with the real terminal.
type lockedBuffer struct {
	mu sync.Mutex
	b  bytes.Buffer
}

func (l *lockedBuffer) Write(p []byte) (int, error) {
	l.mu.Lock()
	defer l.mu.Unlock()
	return l.b.Write(p)
}

func (l *lockedBuffer) String() string {
	l.mu.Lock()
	defer l.mu.Unlock()
	return l.b.String()
}

func runPublishNext(t *testing.T, dir string, args ...string) (int, string) {
	t.Helper()
	out := &lockedBuffer{}
	c := NewCtx(dir, filepath.Join(dir, "bin"), os.Getenv, nil, out, out)
	c.ComposeFiles = []string{"docker-compose.yml"}
	code := Guard(func() int { return c.CmdPublishNext(args) })
	return code, out.String()
}

func lineIndex(lines []string, prefix string) int {
	for i, l := range lines {
		if strings.HasPrefix(l, prefix) {
			return i
		}
	}
	return -1
}

func TestPublishNextPushesAnImageWhileTheSlowerBuildIsStillRunning(t *testing.T) {
	dir, logFile := fakeDockerEnv(t)
	code, out := runPublishNext(t, dir, "prod")
	if code != 0 {
		t.Fatalf("exit %d\n%s", code, out)
	}
	b, _ := os.ReadFile(logFile)
	lines := strings.Split(string(b), "\n")
	frontendPush := lineIndex(lines, "--config "+dir+" push --quiet hub/private:flowkey-frontend-main-v1.0.0")
	backendEnd := lineIndex(lines, "BUILD-END backend")
	if frontendPush < 0 || backendEnd < 0 || frontendPush > backendEnd {
		t.Fatalf("frontend must be pushed before the backend build ends (push at %d, backend end at %d)\n%s\n%s", frontendPush, backendEnd, b, out)
	}
	if !strings.Contains(out, "Timings") || !strings.Contains(out, "push frontend") || !strings.Contains(out, "build backend") {
		t.Fatalf("missing timing summary:\n%s", out)
	}
	// main -> prod: one registry call writes the versioned and the latest tag
	combined := 0
	for _, l := range lines {
		if strings.Contains(l, "imagetools create") && strings.Contains(l, "--tag hub/private:flowkey-backend-prod-v1.0.0 --tag hub/private:flowkey-backend-prod-latest hub/private:flowkey-backend-") {
			combined++
		}
	}
	if combined != 1 {
		t.Fatalf("expected one combined promotion call for the backend, got %d\n%s", combined, b)
	}
}

func TestPublishNextWithoutPipelinePushesAfterEveryBuild(t *testing.T) {
	dir, logFile := fakeDockerEnv(t)
	t.Setenv("PROMOTE_PUBLISH_PIPELINE", "0")
	if code, out := runPublishNext(t, dir); code != 0 {
		t.Fatalf("exit %d\n%s", code, out)
	}
	b, _ := os.ReadFile(logFile)
	lines := strings.Split(string(b), "\n")
	if p, e := lineIndex(lines, "--config "+dir+" push --quiet hub/private:flowkey-frontend"), lineIndex(lines, "BUILD-END backend"); p < e {
		t.Fatalf("without the pipeline the push must wait for every build (push %d, backend end %d)", p, e)
	}
}

func TestBuildDoesNotRetryAnErrorARetryCannotFix(t *testing.T) {
	dir, logFile := fakeDockerEnv(t)
	t.Setenv("FAKE_BUILD_ERROR", "src/app.ts(1,1): error TS2322: bad type")
	code, out := runPublishNext(t, dir)
	if code == 0 {
		t.Fatalf("a failed build must fail the release\n%s", out)
	}
	b, _ := os.ReadFile(logFile)
	if n := strings.Count(string(b), "BUILD-START backend"); n != 1 {
		t.Fatalf("backend was built %d times, want 1\n%s", n, b)
	}
	if v, _ := os.ReadFile(filepath.Join(dir, "VERSION")); strings.TrimSpace(string(v)) != "v1.0.0" {
		t.Fatalf("VERSION must be reverted, got %q", v)
	}
	if strings.Contains(string(b), " push ") {
		t.Fatalf("nothing may be pushed when every build fails\n%s", b)
	}
}

func TestBuildRetriesANetworkFailure(t *testing.T) {
	dir, logFile := fakeDockerEnv(t)
	t.Setenv("FAKE_BUILD_ERROR", "npm error code ECONNRESET")
	c := NewCtx(dir, filepath.Join(dir, "bin"), os.Getenv, nil, &bytes.Buffer{}, &bytes.Buffer{})
	c.ComposeFiles = []string{"docker-compose.yml"}
	if c.BuildServiceWithRetry("backend", 3) {
		t.Fatal("the fake build always fails")
	}
	b, _ := os.ReadFile(logFile)
	if n := strings.Count(string(b), "BUILD-START backend"); n != 3 {
		t.Fatalf("a network failure must use every attempt, built %d times", n)
	}
}
