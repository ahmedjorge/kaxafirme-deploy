package promote

import (
	"fmt"
	"sort"
	"sync"
	"time"
)

// phaseTimes collects how long each phase of a long command took, so the summary at the end shows where the
// time went. It is shared (by pointer) with the per-service copies of the context.
type phaseTimes struct {
	mu    sync.Mutex
	begin time.Time
	items []phaseTime
}

type phaseTime struct {
	name       string
	start, end time.Time
}

func newPhaseTimes() *phaseTimes { return &phaseTimes{begin: time.Now()} }

// timed starts a phase and returns the function that ends it. It does nothing when no timing is collected.
func (c *Ctx) timed(name string) func() {
	p := c.phases
	if p == nil {
		return func() {}
	}
	start := time.Now()
	return func() {
		p.mu.Lock()
		p.items = append(p.items, phaseTime{name, start, time.Now()})
		p.mu.Unlock()
	}
}

// printTimings writes the phases in the order they started, with the wall-clock total.
func (c *Ctx) printTimings() {
	p := c.phases
	if p == nil {
		return
	}
	p.mu.Lock()
	items := append([]phaseTime(nil), p.items...)
	p.mu.Unlock()
	if len(items) == 0 {
		return
	}
	sort.SliceStable(items, func(i, j int) bool { return items[i].start.Before(items[j].start) })
	c.Header("Timings")
	for _, it := range items {
		c.Println(fmt.Sprintf("   %-28s %8s   (+%s)", it.name, roundDuration(it.end.Sub(it.start)), roundDuration(it.start.Sub(p.begin))))
	}
	c.Println(fmt.Sprintf("   %-28s %8s", "total", roundDuration(time.Since(p.begin))))
}

func roundDuration(d time.Duration) time.Duration {
	if d >= time.Minute {
		return d.Round(time.Second)
	}
	return d.Round(100 * time.Millisecond)
}
