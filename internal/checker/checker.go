// Package checker performs concurrent TCP reachability checks.
package checker

import (
	"context"
	"net"
	"sync"
	"time"

	"github.com/lazy-ants/hostwatch/internal/hosts"
)

// Result is the outcome of checking one target.
type Result struct {
	Target  hosts.Target
	Up      bool
	Latency time.Duration
	Err     error
}

// Dialer abstracts net.Dialer so tests can inject failures.
type Dialer interface {
	DialContext(ctx context.Context, network, address string) (net.Conn, error)
}

// Check dials a single target with the given timeout.
func Check(ctx context.Context, d Dialer, t hosts.Target, timeout time.Duration) Result {
	ctx, cancel := context.WithTimeout(ctx, timeout)
	defer cancel()

	start := time.Now()
	conn, err := d.DialContext(ctx, "tcp", t.Addr())
	res := Result{Target: t, Latency: time.Since(start), Err: err, Up: err == nil}
	if conn != nil {
		_ = conn.Close()
	}
	return res
}

// CheckAll checks all targets with at most `workers` concurrent dials and
// returns results in the same order as the input.
func CheckAll(ctx context.Context, d Dialer, targets []hosts.Target, timeout time.Duration, workers int) []Result {
	if workers < 1 {
		workers = 1
	}
	results := make([]Result, len(targets))
	sem := make(chan struct{}, workers)
	var wg sync.WaitGroup
	for i, t := range targets {
		wg.Add(1)
		sem <- struct{}{}
		go func(i int, t hosts.Target) {
			defer wg.Done()
			defer func() { <-sem }()
			results[i] = Check(ctx, d, t, timeout)
		}(i, t)
	}
	wg.Wait()
	return results
}
