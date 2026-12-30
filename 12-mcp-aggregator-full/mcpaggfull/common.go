package main

import (
	"context"
	"crypto/rand"
	"encoding/hex"
	"fmt"
	"os"
	"slices"
	"strings"
	"time"

	"la-boiste/experimentations/mcpaggfull/internal/stack"
	experiment "la-boiste/experimentations/sdk"
)

var bg = context.Background()

func randHex(n int) string {
	b := make([]byte, n)
	rand.Read(b) //nolint:errcheck // never fails
	return hex.EncodeToString(b)
}

func trunc(s string, n int) string {
	if len(s) > n {
		return s[:n] + "..."
	}
	return s
}

// mask hides the personal paths in a text for a log.
func mask(s string) string {
	s = strings.ReplaceAll(s, strings.TrimSuffix(os.TempDir(), "/"), "$TMPDIR")
	if h, err := os.UserHomeDir(); err == nil && h != "" {
		s = strings.ReplaceAll(s, h, "~")
	}
	return s
}

type base struct {
	experiment.Info
	cleanups []func()
}

var _ experiment.Teardowner = (*base)(nil)

func (b *base) Teardown(*experiment.E) {
	for _, f := range slices.Backward(b.cleanups) {
		f()
	}
	b.cleanups = nil
}

func reg(id, name, domain, desc string) base {
	return base{Info: experiment.Info{ID: id, Name: name, Domain: domain, Description: desc}}
}

// shared is the state of the series.
var shared struct {
	st       *stack.Stack
	stopHTTP func()
	a, b     *client

	toolsCaps, toolsNone []string // F1: tools of a direct client with and without capabilities
	argsPromptText       string
	promptNames          []string
	res, tpl             []string // F1: direct resources and templates
	argsPromptArgs       string

	procMem, procEv int // F3: process counts
	nTools          int
	resA            string
	resB            string
	promptCount     int
	tplCount        int
	resCount        int
}

type logger struct{ e *experiment.E }

func (l logger) Log(f string, a ...any)  { l.e.Log(f, a...) }
func (l logger) Warn(f string, a ...any) { l.e.Warn(f, a...) }

func use(e *experiment.E) {
	if shared.st != nil {
		shared.st.SetLog(e.Log)
	}
}

func need(e *experiment.E, ok bool, what string) bool {
	use(e)
	if !ok {
		e.Skip("prerequisite", what+" is not available")
	}
	return ok
}

// stdioCount counts the processes of a pattern in the stdio VM. The pattern
// has a bracket in its first letter, so the shell of the command does not match.
func stdioCount(pat string) (int, error) {
	r, err := shared.st.Stdio.Exec(bg, "pgrep -f '"+pat+"' | wc -l", time.Minute)
	if err != nil {
		return 0, err
	}
	var n int
	_, err = fmt.Sscan(strings.TrimSpace(r.Stdout), &n)
	return n, err
}

const (
	patMem = "[m]cp-server-memory"
	patEv  = "[m]cp-server-everything stdio"
)

func pidAlive(pid uint32) bool {
	r, err := shared.st.Stdio.Exec(bg, fmt.Sprintf("kill -0 %d", pid), time.Minute)
	return err == nil && r.Code == 0
}

// logsAfter returns the aggregator log lines from index from that contain all the parts.
func logsAfter(from int, parts ...string) []string {
	var out []string
	for _, l := range shared.st.Agg.Logs(from) {
		ok := true
		for _, p := range parts {
			if !strings.Contains(l, p) {
				ok = false
			}
		}
		if ok {
			out = append(out, l)
		}
	}
	return out
}
