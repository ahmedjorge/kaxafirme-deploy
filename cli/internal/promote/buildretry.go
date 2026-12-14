package promote

import (
	"io"
	"regexp"
	"sync"
)

// transientBuildError matches the build output of failures worth repeating: registry and package-manager
// network trouble. A compile error, a bad Dockerfile or a missing file fails the same way every time, so
// retrying it only adds the waits between attempts.
var transientBuildError = regexp.MustCompile(`(?i)` + `(` +
	`ECONNRESET|ECONNREFUSED|ETIMEDOUT|ESOCKETTIMEDOUT|ENOTFOUND|EAI_AGAIN|EPIPE|socket hang up|` +
	`network error|network timeout|network is unreachable|tls handshake|i/o timeout|connection reset|` +
	`connection refused|unexpected eof|temporary failure|no such host|context deadline exceeded|` +
	`toomanyrequests|too many requests|rate limit|service unavailable|bad gateway|gateway time-?out|` +
	`failed to (fetch|resolve|do request|copy|authorize)|error pulling|received unexpected http status: 5\d\d|` +
	`unexpected status( code)?:? 5\d\d|npm error code (E(CONN|TIMEDOUT|RESET|AI_AGAIN|NOTFOUND)|ECONNRESET)` +
	`)`)

// transientBuildFailure reports whether a failed build's output looks like a network or registry failure.
// PROMOTE_BUILD_RETRY_ALL=1 brings back the old behaviour of retrying every failure.
func (c *Ctx) transientBuildFailure(output string) bool {
	if c.lookup("PROMOTE_BUILD_RETRY_ALL") == "1" {
		return true
	}
	return transientBuildError.MatchString(output)
}

// tailWriter forwards everything to w and keeps the last max bytes, to classify a failed build afterwards.
type tailWriter struct {
	mu  sync.Mutex
	w   io.Writer
	max int
	buf []byte
}

func newTailWriter(w io.Writer, max int) *tailWriter { return &tailWriter{w: w, max: max} }

func (t *tailWriter) Write(p []byte) (int, error) {
	t.mu.Lock()
	t.buf = append(t.buf, p...)
	if len(t.buf) > t.max {
		t.buf = append([]byte(nil), t.buf[len(t.buf)-t.max:]...)
	}
	t.mu.Unlock()
	return t.w.Write(p)
}

func (t *tailWriter) String() string {
	t.mu.Lock()
	defer t.mu.Unlock()
	return string(t.buf)
}
