package main

import (
	"bytes"
	"encoding/json"
	"errors"
	"net"
	"strings"
	"testing"
)

func TestRunUpAndDownExitCodes(t *testing.T) {
	ln, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	defer ln.Close()
	go func() {
		for {
			c, err := ln.Accept()
			if err != nil {
				return
			}
			c.Close()
		}
	}()

	var out, errb bytes.Buffer
	if code := run([]string{ln.Addr().String()}, strings.NewReader(""), &out, &errb); code != 0 {
		t.Fatalf("exit %d, stderr=%q", code, errb.String())
	}
	if !strings.Contains(out.String(), "UP") {
		t.Fatalf("missing UP in %q", out.String())
	}

	out.Reset()
	closed := ln.Addr().String()
	ln.Close()
	if code := run([]string{"-timeout", "300ms", closed}, strings.NewReader(""), &out, &errb); code != 1 {
		t.Fatalf("expected exit 1 for closed port, got %d", code)
	}
}

func TestRunReadsStdinAndRejectsBadInput(t *testing.T) {
	var out, errb bytes.Buffer
	if code := run([]string{"-f", "-"}, strings.NewReader("not-a-target\n"), &out, &errb); code != 2 {
		t.Fatalf("expected exit 2, got %d", code)
	}
	if !strings.Contains(errb.String(), "line 1") {
		t.Fatalf("stderr = %q", errb.String())
	}
	if code := run(nil, strings.NewReader(""), &out, &errb); code != 2 {
		t.Fatalf("no targets should exit 2, got %d", code)
	}
}

func TestRunAcceptsFlagsAfterTargets(t *testing.T) {
	ln, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	closed := ln.Addr().String()
	ln.Close()

	var out, errb bytes.Buffer
	code := run([]string{closed, "-timeout", "300ms"}, strings.NewReader(""), &out, &errb)
	if code != 1 {
		t.Fatalf("exit %d, stderr=%q, stdout=%q", code, errb.String(), out.String())
	}
	if !strings.Contains(out.String(), closed) {
		t.Fatalf("target missing from output: %q", out.String())
	}
}

func TestRunJSONOutput(t *testing.T) {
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
	up := ln.Addr().String()

	dead, _ := net.Listen("tcp", "127.0.0.1:0")
	down := dead.Addr().String()
	dead.Close()

	var out, errb bytes.Buffer
	code := run([]string{"-json", "-timeout", "300ms", up, down}, strings.NewReader(""), &out, &errb)
	if code != 1 {
		t.Fatalf("exit %d, stderr=%q", code, errb.String())
	}
	var got []struct {
		Target string `json:"target"`
		Up     bool   `json:"up"`
		Error  string `json:"error"`
	}
	if err := json.Unmarshal(out.Bytes(), &got); err != nil {
		t.Fatalf("invalid JSON %q: %v", out.String(), err)
	}
	if len(got) != 2 || !got[0].Up || got[0].Target != up || got[1].Up || got[1].Error == "" {
		t.Fatalf("unexpected result: %+v", got)
	}
	ln.Close()
}

func TestRunTableSaysWhyATargetIsDown(t *testing.T) {
	ln, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	defer ln.Close()
	dead, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	up, down := ln.Addr().String(), dead.Addr().String()
	dead.Close()

	var out, errb bytes.Buffer
	if code := run([]string{up, down}, strings.NewReader(""), &out, &errb); code != 1 {
		t.Fatalf("exit %d, stderr=%q", code, errb.String())
	}
	lines := strings.Split(strings.TrimSpace(out.String()), "\n")
	if len(lines) != 3 {
		t.Fatalf("want a header and 2 rows, got %q", out.String())
	}
	if f := strings.Fields(lines[1]); len(f) != 4 || f[0] != "UP" || f[3] != "-" {
		t.Errorf("up row = %q", lines[1])
	}
	if !strings.HasPrefix(lines[2], "DOWN") || !strings.HasSuffix(lines[2], "connection refused") {
		t.Errorf("down row = %q", lines[2])
	}
	if n := strings.Count(lines[2], down); n != 1 {
		t.Errorf("address appears %d times in %q", n, lines[2])
	}
}

func TestReason(t *testing.T) {
	cases := []struct {
		err  error
		want string
	}{
		{&net.OpError{Op: "dial", Net: "tcp", Err: &net.DNSError{Err: "no such host", Name: "nope.invalid"}}, "lookup nope.invalid: no such host"},
		{&net.OpError{Op: "dial", Net: "tcp", Err: errors.New("i/o timeout")}, "i/o timeout"},
		{errors.New("boom"), "boom"},
	}
	for _, c := range cases {
		if got := reason(c.err); got != c.want {
			t.Errorf("reason(%v) = %q, want %q", c.err, got, c.want)
		}
	}
}

func TestRunRejectsATimeoutNoTargetCanMeet(t *testing.T) {
	ln, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	defer ln.Close()
	for _, timeout := range []string{"0", "-1s"} {
		var out, errb bytes.Buffer
		if code := run([]string{"-timeout", timeout, ln.Addr().String()}, strings.NewReader(""), &out, &errb); code != 2 {
			t.Errorf("-timeout %s: exit %d, want 2", timeout, code)
		}
		if out.Len() != 0 || !strings.Contains(errb.String(), "-timeout") {
			t.Errorf("-timeout %s: stdout=%q stderr=%q", timeout, out.String(), errb.String())
		}
	}
}
