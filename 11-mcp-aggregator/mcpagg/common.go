package main

import (
	"context"
	"crypto/rand"
	"encoding/hex"
	"fmt"
	"os"
	"slices"
	"strings"
	"sync"
	"time"

	"la-boiste/experimentations/mcpagg/internal/stack"
	"la-boiste/experimentations/mcpagg/internal/vm"
	experiment "la-boiste/experimentations/sdk"
)

var bg = context.Background()

// --- Values of this run, for the scans.

var values struct {
	mu  sync.Mutex
	all []string
}

func newValue(kind string) string {
	v := "lbsec-" + kind + "-" + randHex(10)
	values.mu.Lock()
	values.all = append(values.all, v)
	values.mu.Unlock()
	return v
}

func allValues() []string {
	values.mu.Lock()
	defer values.mu.Unlock()
	return slices.Clone(values.all)
}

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

// mask hides the test values and the personal paths in a text for a log.
func mask(s string) string {
	for _, v := range allValues() {
		s = strings.ReplaceAll(s, v, "<"+v[:strings.LastIndex(v, "-")]+">")
	}
	s = strings.ReplaceAll(s, strings.TrimSuffix(os.TempDir(), "/"), "$TMPDIR")
	if h, err := os.UserHomeDir(); err == nil && h != "" {
		s = strings.ReplaceAll(s, h, "~")
	}
	return s
}

// --- base and shared state.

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

func (b *base) onCleanup(f func()) { b.cleanups = append(b.cleanups, f) }

func reg(id, name, domain, desc string) base {
	return base{Info: experiment.Info{ID: id, Name: name, Domain: domain, Description: desc}}
}

// shared is the state of the series: one stack, one client. A test that
// needs a part that an earlier test did not make is SKIP.
var shared struct {
	st             *stack.Stack
	secret         string
	cli            *client
	sessionID      string
	nMemory        int      // tools of the memory server (A1)
	nEverything    int      // tools of the everything server (A2)
	everything     []string // names without prefix, A3
	memoryPID      uint32   // PID in A5
	killedAt       time.Time
	listCountA3    int
	allNamesA3     []string
	resA11, tplA11 []string // resources and templates through the URL
	staticText     string
	staticURI      string
	subscribed     bool // the subscription of A13 worked
}

// logger adapts E to the VM helper.
type logger struct{ e *experiment.E }

func (l logger) Log(f string, a ...any)  { l.e.Log(f, a...) }
func (l logger) Warn(f string, a ...any) { l.e.Warn(f, a...) }

// ensureStack starts the VMs once, for the series.
func ensureStack(e *experiment.E) error {
	if shared.st != nil {
		shared.st.SetLog(e.Log)
		return nil
	}
	shared.secret = newValue("secret")
	st, err := stack.Up(bg, logger{e}, shared.secret)
	if err != nil {
		st.Down(bg)
		return err
	}
	shared.st = st
	st.SetLog(e.Log)
	e.Log("placeholder in the stdio VM: %s", mask(st.Placeholder))
	return nil
}

// need reports whether a test can run; if not it records a SKIP.
func need(e *experiment.E, ok bool, what string) bool {
	if shared.st != nil {
		shared.st.SetLog(e.Log)
	}
	if !ok {
		e.Skip("prerequisite", what+" is not available")
	}
	return ok
}

// --- scan of the VM.

// scanProcesses dumps the env and command line of every process of the VM to
// the host, and searches the dump there. The needles never go into the VM. A
// planted control, in the env of a process, must be found first.
func scanProcesses(e *experiment.E, v *vm.VM, needles ...string) (map[string]bool, error) {
	ctl := "lbsec-control-" + randHex(8)
	if err := v.Spawn(bg, fmt.Sprintf("exec env LBCTL=%s sleep 120", ctl)); err != nil {
		return nil, err
	}
	defer v.Exec(bg, "pkill -f 'sleep 120'", time.Minute) //nolint:errcheck // cleanup
	time.Sleep(500 * time.Millisecond)
	res, err := v.Exec(bg, "cat /proc/[0-9]*/environ /proc/[0-9]*/cmdline 2>/dev/null", time.Minute)
	if err != nil {
		return nil, err
	}
	e.Log("scan: %d bytes dumped from %s", len(res.Stdout), v.Name)
	if !strings.Contains(res.Stdout, ctl) {
		return nil, fmt.Errorf("planted control not found: the scan is broken")
	}
	found := map[string]bool{}
	for _, n := range needles {
		found[n] = strings.Contains(res.Stdout, n)
	}
	return found, nil
}
