// Command hostwatch checks TCP reachability of host:port targets.
package main

import (
	"context"
	"encoding/json"
	"errors"
	"flag"
	"fmt"
	"io"
	"net"
	"os"
	"strings"
	"text/tabwriter"
	"time"

	"github.com/lazy-ants/hostwatch/internal/checker"
	"github.com/lazy-ants/hostwatch/internal/hosts"
)

func main() { os.Exit(run(os.Args[1:], os.Stdin, os.Stdout, os.Stderr)) }

func run(args []string, stdin io.Reader, stdout, stderr io.Writer) int {
	fs := flag.NewFlagSet("hostwatch", flag.ContinueOnError)
	fs.SetOutput(stderr)
	file := fs.String("f", "", "file with one host:port per line (\"-\" for stdin)")
	timeout := fs.Duration("timeout", 3*time.Second, "per-target dial timeout")
	workers := fs.Int("workers", 8, "max concurrent checks")
	asJSON := fs.Bool("json", false, "print results as a JSON array")
	positional, err := parseInterspersed(fs, args)
	if err != nil {
		return 2
	}
	if *timeout <= 0 {
		// No dial can finish in time, so every target would be reported as down.
		fmt.Fprintf(stderr, "error: -timeout must be greater than 0, got %s\n", *timeout)
		return 2
	}

	targets, err := loadTargets(*file, positional, stdin)
	if err != nil {
		fmt.Fprintln(stderr, "error:", err)
		return 2
	}
	if len(targets) == 0 {
		fmt.Fprintln(stderr, "usage: hostwatch [-f file] [-timeout 3s] [-workers 8] [host:port ...]")
		return 2
	}

	results := checker.CheckAll(context.Background(), &netDialer, targets, *timeout, *workers)
	if *asJSON {
		return writeJSON(stdout, results)
	}
	tw := tabwriter.NewWriter(stdout, 0, 4, 2, ' ', 0)
	fmt.Fprintln(tw, "STATUS\tLATENCY\tTARGET\tERROR")
	down := 0
	for _, r := range results {
		status, why := "UP", "-"
		if !r.Up {
			status, why = "DOWN", reason(r.Err)
			down++
		}
		fmt.Fprintf(tw, "%s\t%s\t%s\t%s\n", status, r.Latency.Round(time.Millisecond), r.Target.Addr(), why)
	}
	tw.Flush()
	if down > 0 {
		return 1
	}
	return 0
}

// reason shortens a dial error for the table: the "dial tcp <address>:" part that net adds
// would repeat the target column.
func reason(err error) string {
	var op *net.OpError
	if errors.As(err, &op) && op.Err != nil {
		return op.Err.Error()
	}
	return err.Error()
}

type jsonResult struct {
	Target    string  `json:"target"`
	Up        bool    `json:"up"`
	LatencyMS float64 `json:"latency_ms"`
	Error     string  `json:"error,omitempty"`
}

func writeJSON(w io.Writer, results []checker.Result) int {
	out := make([]jsonResult, 0, len(results))
	exit := 0
	for _, r := range results {
		jr := jsonResult{Target: r.Target.Addr(), Up: r.Up, LatencyMS: float64(r.Latency.Microseconds()) / 1000}
		if r.Err != nil {
			jr.Error = r.Err.Error()
			exit = 1
		}
		out = append(out, jr)
	}
	enc := json.NewEncoder(w)
	enc.SetIndent("", "  ")
	if err := enc.Encode(out); err != nil {
		return 2
	}
	return exit
}

// parseInterspersed parses flags that appear before, between or after positional
// arguments (the standard flag package stops at the first positional one).
func parseInterspersed(fs *flag.FlagSet, args []string) ([]string, error) {
	var positional []string
	for {
		if err := fs.Parse(args); err != nil {
			return nil, err
		}
		rest := fs.Args()
		if len(rest) == 0 {
			return positional, nil
		}
		positional = append(positional, rest[0])
		args = rest[1:]
	}
}

func loadTargets(file string, positional []string, stdin io.Reader) ([]hosts.Target, error) {
	var targets []hosts.Target
	if file != "" {
		var r io.Reader = stdin
		if file != "-" {
			f, err := os.Open(file)
			if err != nil {
				return nil, err
			}
			defer f.Close()
			r = f
		}
		t, err := hosts.Parse(r)
		if err != nil {
			return nil, err
		}
		targets = append(targets, t...)
	}
	if len(positional) > 0 {
		t, err := hosts.Parse(strings.NewReader(strings.Join(positional, "\n")))
		if err != nil {
			return nil, err
		}
		targets = append(targets, t...)
	}
	return targets, nil
}
