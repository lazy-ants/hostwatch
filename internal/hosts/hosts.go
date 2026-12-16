// Package hosts parses host lists in "host:port" format.
package hosts

import (
	"bufio"
	"fmt"
	"io"
	"net"
	"strconv"
	"strings"
)

// Target is a single host:port pair to check.
type Target struct {
	Host string
	Port int
}

// Addr returns the dialable address, e.g. "example.com:443".
func (t Target) Addr() string { return net.JoinHostPort(t.Host, strconv.Itoa(t.Port)) }

// Parse reads one target per line. Blank lines and lines starting with "#"
// are ignored; trailing "# comments" are stripped.
func Parse(r io.Reader) ([]Target, error) {
	var out []Target
	sc := bufio.NewScanner(r)
	for n := 1; sc.Scan(); n++ {
		line := sc.Text()
		if i := strings.Index(line, "#"); i >= 0 {
			line = line[:i]
		}
		line = strings.TrimSpace(line)
		if line == "" {
			continue
		}
		t, err := ParseTarget(line)
		if err != nil {
			return nil, fmt.Errorf("line %d: %w", n, err)
		}
		out = append(out, t)
	}
	return out, sc.Err()
}

// ParseTarget parses a single "host:port" string (IPv6 as "[::1]:80").
func ParseTarget(s string) (Target, error) {
	host, portStr, err := net.SplitHostPort(s)
	if err != nil {
		return Target{}, fmt.Errorf("invalid target %q: %w", s, err)
	}
	if host == "" {
		return Target{}, fmt.Errorf("invalid target %q: empty host", s)
	}
	port, err := strconv.Atoi(portStr)
	if err != nil || port < 1 || port > 65535 {
		return Target{}, fmt.Errorf("invalid target %q: port must be 1-65535", s)
	}
	return Target{Host: host, Port: port}, nil
}
