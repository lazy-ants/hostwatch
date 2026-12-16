package hosts

import (
	"strings"
	"testing"
)

func TestParseSkipsCommentsAndBlankLines(t *testing.T) {
	in := "# header\n\nexample.com:443  # prod\n127.0.0.1:8080\n[::1]:22\n"
	got, err := Parse(strings.NewReader(in))
	if err != nil {
		t.Fatal(err)
	}
	want := []Target{{"example.com", 443}, {"127.0.0.1", 8080}, {"::1", 22}}
	if len(got) != len(want) {
		t.Fatalf("got %d targets, want %d: %+v", len(got), len(want), got)
	}
	for i := range want {
		if got[i] != want[i] {
			t.Errorf("target %d = %+v, want %+v", i, got[i], want[i])
		}
	}
}

func TestParseTargetErrors(t *testing.T) {
	for _, in := range []string{"example.com", "example.com:", ":80", "example.com:0", "example.com:70000", "example.com:http"} {
		if _, err := ParseTarget(in); err == nil {
			t.Errorf("ParseTarget(%q) expected error", in)
		}
	}
}

func TestParseReportsLineNumber(t *testing.T) {
	_, err := Parse(strings.NewReader("ok.test:80\nbroken\n"))
	if err == nil || !strings.Contains(err.Error(), "line 2") {
		t.Fatalf("expected error mentioning line 2, got %v", err)
	}
}

func TestAddrJoinsIPv6(t *testing.T) {
	if got := (Target{"::1", 22}).Addr(); got != "[::1]:22" {
		t.Fatalf("Addr() = %q", got)
	}
}
