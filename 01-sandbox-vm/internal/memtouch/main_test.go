package main

import (
	"bytes"
	"regexp"
	"strings"
	"testing"
)

func TestTouchPages(t *testing.T) {
	b := make([]byte, 10*pageSize+1)
	if n := touchPages(b); n != 11 {
		t.Fatalf("pages = %d, want 11", n)
	}
	for i := 0; i < len(b); i += pageSize {
		if b[i] == 0 {
			t.Fatalf("page at %d not written", i)
		}
	}
}

func TestParseVmRSS(t *testing.T) {
	kb, err := parseVmRSS("Name:\tx\nVmRSS:\t  12345 kB\nThreads:\t1\n")
	if err != nil || kb != 12345 {
		t.Fatalf("got %d, %v", kb, err)
	}
	if _, err := parseVmRSS("Name:\tx\n"); err == nil {
		t.Fatal("want an error without VmRSS")
	}
}

func TestFormat(t *testing.T) {
	if got := formatReady(300, 512, 42); got != "ready heap=300 stack=512 rss_kb=42" {
		t.Fatal(got)
	}
	if got := formatReleased(7); got != "released rss_kb=7" {
		t.Fatal(got)
	}
}

func TestRunReady(t *testing.T) {
	var out, errb bytes.Buffer
	if code := run([]string{"--heap", "8", "--stack", "2"}, strings.NewReader(""), &out, &errb); code != 0 {
		t.Fatalf("exit %d: %s", code, errb.String())
	}
	if !regexp.MustCompile(`^ready heap=8 stack=2 rss_kb=-?\d+\n$`).MatchString(out.String()) {
		t.Fatalf("bad output %q", out.String())
	}
}

func TestRunHoldRelease(t *testing.T) {
	var out, errb bytes.Buffer
	code := run([]string{"--heap", "4", "--hold"}, strings.NewReader("release\nexit\n"), &out, &errb)
	lines := strings.Split(strings.TrimSpace(out.String()), "\n")
	if code != 0 || len(lines) != 2 || !strings.HasPrefix(lines[0], "ready heap=4 stack=0 ") || !strings.HasPrefix(lines[1], "released rss_kb=") {
		t.Fatalf("exit %d, output %q, err %q", code, out.String(), errb.String())
	}
}

func TestRunReleaseFlagAndBadFlag(t *testing.T) {
	var out, errb bytes.Buffer
	if code := run([]string{"--heap", "4", "--release"}, strings.NewReader(""), &out, &errb); code != 0 || !strings.Contains(out.String(), "released rss_kb=") {
		t.Fatalf("exit %d, output %q", code, out.String())
	}
	if code := run([]string{"--heap", "-1"}, strings.NewReader(""), &out, &errb); code != 2 {
		t.Fatalf("negative heap: exit %d, want 2", code)
	}
}
