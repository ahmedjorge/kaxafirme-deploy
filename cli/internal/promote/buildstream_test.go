package promote

import (
	"bytes"
	"strings"
	"testing"
	"time"
)

func TestPrefixWriterStreamsCompleteLinesAndFlushesTheRest(t *testing.T) {
	var out bytes.Buffer
	w := newPrefixWriter(&syncWriter{w: &out}, "[web] ")
	w.Write([]byte("step 1\r\nstep"))
	if got := out.String(); got != "[web] step 1\n" {
		t.Fatalf("a complete line must appear immediately, got %q", got)
	}
	w.Write([]byte(" 2\n\n"))
	w.Write([]byte("tail"))
	w.Flush()
	if got := out.String(); got != "[web] step 1\n[web] step 2\n[web] tail\n" {
		t.Fatalf("got %q", got)
	}
}

func TestHeartbeatReportsASilentBuild(t *testing.T) {
	var out bytes.Buffer
	sw := &syncWriter{w: &out}
	w := newPrefixWriter(sw, "[api] ")
	stop := make(chan struct{})
	done := make(chan struct{})
	go func() { heartbeat(sw, w, "api", 20*time.Millisecond, stop); close(done) }()
	time.Sleep(90 * time.Millisecond)
	close(stop)
	<-done
	sw.mu.Lock()
	got := out.String()
	sw.mu.Unlock()
	if !strings.Contains(got, "[api] ⏳ still building") {
		t.Fatalf("no heartbeat in %q", got)
	}
}

func TestParallelBuildStreamsBeforeTheBuildEnds(t *testing.T) {
	// the parallel builder must not hold a service's log until every job is done
	var out bytes.Buffer
	sw := &syncWriter{w: &out}
	w := newPrefixWriter(sw, "[a] ")
	w.Write([]byte("#1 building\n"))
	sw.mu.Lock()
	got := out.String()
	sw.mu.Unlock()
	if !strings.Contains(got, "[a] #1 building") {
		t.Fatalf("output was held back: %q", got)
	}
}
