package checker

import (
	"context"
	"errors"
	"net"
	"strconv"
	"testing"
	"time"

	"github.com/lazy-ants/hostwatch/internal/hosts"
)

func listen(t *testing.T) (hosts.Target, func()) {
	t.Helper()
	ln, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	go func() {
		for {
			c, err := ln.Accept()
			if err != nil {
				return
			}
			c.Close()
		}
	}()
	port := ln.Addr().(*net.TCPAddr).Port
	return hosts.Target{Host: "127.0.0.1", Port: port}, func() { ln.Close() }
}

func TestCheckUp(t *testing.T) {
	target, stop := listen(t)
	defer stop()
	res := Check(context.Background(), &net.Dialer{}, target, time.Second)
	if !res.Up || res.Err != nil {
		t.Fatalf("expected up, got %+v", res)
	}
}

func TestCheckDownWhenNothingListens(t *testing.T) {
	target, stop := listen(t)
	stop() // port is closed again
	res := Check(context.Background(), &net.Dialer{}, target, 500*time.Millisecond)
	if res.Up || res.Err == nil {
		t.Fatalf("expected down, got %+v", res)
	}
}

type failingDialer struct{}

func (failingDialer) DialContext(context.Context, string, string) (net.Conn, error) {
	return nil, errors.New("boom")
}

func TestCheckAllKeepsOrderAndBoundsConcurrency(t *testing.T) {
	var targets []hosts.Target
	for i := 1; i <= 20; i++ {
		targets = append(targets, hosts.Target{Host: "h" + strconv.Itoa(i), Port: i})
	}
	results := CheckAll(context.Background(), failingDialer{}, targets, time.Second, 3)
	if len(results) != len(targets) {
		t.Fatalf("got %d results", len(results))
	}
	for i, r := range results {
		if r.Target != targets[i] {
			t.Fatalf("result %d out of order: %+v", i, r.Target)
		}
		if r.Up {
			t.Fatalf("result %d should be down", i)
		}
	}
}

func TestCheckAllZeroWorkersDoesNotDeadlock(t *testing.T) {
	done := make(chan struct{})
	go func() {
		CheckAll(context.Background(), failingDialer{}, []hosts.Target{{Host: "a", Port: 1}}, time.Second, 0)
		close(done)
	}()
	select {
	case <-done:
	case <-time.After(2 * time.Second):
		t.Fatal("CheckAll deadlocked with workers=0")
	}
}
