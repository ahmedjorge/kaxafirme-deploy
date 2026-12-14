package promote

import (
	"fmt"
	"sync"
)

// paced reports whether registry calls keep the conservative spacing (the 2s throttle and the waits between
// services). An authenticated account is far below the Docker Hub abuse limits with the handful of calls a
// publish makes, so it is not paced; PROMOTE_API_THROTTLE=1 forces the old spacing back.
func (c *Ctx) paced() bool {
	return c.lookup("PROMOTE_API_THROTTLE") == "1" || c.CheckDockerAuth() == "unauthenticated"
}

// registryJobs is how many services are pushed or promoted at once (PROMOTE_PUSH_JOBS, default 3; 1 = serial).
// A paced run stays serial: its whole point is to space the calls.
func (c *Ctx) registryJobs() int {
	if c.paced() {
		return 1
	}
	jobs := 3
	if v := c.lookup("PROMOTE_PUSH_JOBS"); v != "" {
		fmt.Sscanf(v, "%d", &jobs)
	}
	if jobs < 1 {
		jobs = 1
	}
	return jobs
}

// eachService runs fn once per name, with at most jobs at a time. In parallel every run gets its own copy of
// the context whose output is prefixed with the name, one complete line at a time; serially it is c itself.
// fn must not call Exit nor Setenv: it reports through its return value, collected in order.
func (c *Ctx) eachService(jobs int, names []string, fn func(sub *Ctx, i int) bool) []bool {
	results := make([]bool, len(names))
	if jobs <= 1 || len(names) <= 1 {
		for i := range names {
			results[i] = fn(c, i)
		}
		return results
	}
	out := &syncWriter{w: c.Out}
	sem := make(chan struct{}, jobs)
	var wg sync.WaitGroup
	for i, name := range names {
		wg.Add(1)
		sem <- struct{}{}
		go func(i int, name string) {
			defer wg.Done()
			defer func() { <-sem }()
			sub := *c
			w := newPrefixWriter(out, "["+name+"] ")
			sub.Out, sub.Err, sub.logger = w, w, logger{out: w}
			results[i] = fn(&sub, i)
			w.Flush()
		}(i, name)
	}
	wg.Wait()
	return results
}
