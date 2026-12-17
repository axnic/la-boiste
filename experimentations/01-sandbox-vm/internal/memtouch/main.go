// Command memtouch allocates real process memory (heap and stack) in the
// guest, so that an experiment measures resident process memory and not the
// page cache of a tmpfs. It is built for linux by the build package and runs in
// the micro-VM.
//
//	memtouch --heap 512 --stack 512 --hold
//
// It prints "ready heap=<MiB> stack=<MiB> rss_kb=<VmRSS>" once everything is
// resident. With --hold it then waits; the line "release" on stdin (or the
// signal SIGUSR1) frees the heap and prints "released rss_kb=<VmRSS>", the
// line "exit" (or stdin closing, SIGTERM, SIGINT) ends the process. The stack
// stays resident while the process holds: it is released when the process ends.
package main

import (
	"bufio"
	"flag"
	"fmt"
	"io"
	"os"
	"os/signal"
	"runtime"
	"runtime/debug"
	"strconv"
	"strings"
	"syscall"
)

const (
	pageSize = 4096
	// frameKiB is the size of one recursion frame of the stack growth.
	frameKiB = 256
)

func main() { os.Exit(run(os.Args[1:], os.Stdin, os.Stdout, os.Stderr)) }

// proc is the memory held by the process.
type proc struct {
	heap []byte
	out  io.Writer
}

// run executes memtouch and returns the exit code.
func run(args []string, stdin io.Reader, stdout, stderr io.Writer) int {
	fs := flag.NewFlagSet("memtouch", flag.ContinueOnError)
	fs.SetOutput(stderr)
	heapMiB := fs.Int("heap", 0, "MiB of heap to allocate and write")
	stackMiB := fs.Int("stack", 0, "MiB of goroutine stack to grow and write")
	hold := fs.Bool("hold", false, "stay alive after allocating, until stdin closes or SIGTERM")
	release := fs.Bool("release", false, "free the heap once allocated, then report")
	if err := fs.Parse(args); err != nil {
		return 2
	}
	if *heapMiB < 0 || *stackMiB < 0 {
		fmt.Fprintln(stderr, "memtouch: --heap and --stack must not be negative")
		return 2
	}
	// The stack grows by doubling, so it can be up to twice what the frames need.
	debug.SetMaxStack((4**stackMiB + 64) << 20)

	p := &proc{out: stdout}
	if *heapMiB > 0 {
		p.heap = make([]byte, *heapMiB<<20)
		touchPages(p.heap)
	}
	// The ready line, the release and the hold all run at the bottom of the
	// recursion so that the stack is still in use (resident) while they run.
	var sig chan os.Signal
	if *hold { // registered before "ready", so a signal sent after it is never lost
		sig = make(chan os.Signal, 1)
		signal.Notify(sig, syscall.SIGTERM, syscall.SIGINT, syscall.SIGUSR1)
	}
	growStack(*stackMiB*1024/frameKiB, func() {
		fmt.Fprintln(stdout, formatReady(*heapMiB, *stackMiB, selfRSSKB()))
		if *release {
			p.releaseHeap()
		}
		if *hold {
			p.hold(stdin, sig)
		}
	})
	runtime.KeepAlive(p)
	return 0
}

// touchPages writes a non-zero byte in every page of b, so that each page is
// really allocated (zero pages may stay unmapped). It returns the page count.
func touchPages(b []byte) int {
	n := 0
	for i := 0; i < len(b); i += pageSize {
		b[i] = byte(i/pageSize) | 1
		n++
	}
	return n
}

// growStack recurses depth times with frames of frameKiB, writing a non-zero
// byte in every page of each frame, then calls fn at the bottom.
//
//go:noinline
func growStack(depth int, fn func()) int {
	var frame [frameKiB << 10]byte
	for i := 0; i < len(frame); i += pageSize {
		frame[i] = 1
	}
	if depth <= 0 {
		fn()
		return int(frame[0])
	}
	return growStack(depth-1, fn) + int(frame[pageSize])
}

// releaseHeap drops the heap, gives it back to the OS and reports.
func (p *proc) releaseHeap() {
	p.heap = nil
	debug.FreeOSMemory()
	fmt.Fprintln(p.out, formatReleased(selfRSSKB()))
}

// hold waits for commands on in, signals, or the end of in.
func (p *proc) hold(in io.Reader, sig <-chan os.Signal) {
	lines := make(chan string)
	go func() {
		defer close(lines)
		sc := bufio.NewScanner(in)
		for sc.Scan() {
			lines <- strings.TrimSpace(sc.Text())
		}
	}()
	for {
		select {
		case s := <-sig:
			if s != syscall.SIGUSR1 {
				return
			}
			p.releaseHeap()
		case l, ok := <-lines:
			if !ok || l == "exit" {
				return
			}
			if l == "release" {
				p.releaseHeap()
			}
		}
	}
}

// formatReady builds the line printed once the memory is allocated.
func formatReady(heapMiB, stackMiB int, rssKB int64) string {
	return fmt.Sprintf("ready heap=%d stack=%d rss_kb=%d", heapMiB, stackMiB, rssKB)
}

// formatReleased builds the line printed after the release.
func formatReleased(rssKB int64) string { return fmt.Sprintf("released rss_kb=%d", rssKB) }

// selfRSSKB returns VmRSS of this process, or -1 when /proc is not available.
func selfRSSKB() int64 {
	b, err := os.ReadFile("/proc/self/status")
	if err != nil {
		return -1
	}
	kb, err := parseVmRSS(string(b))
	if err != nil {
		return -1
	}
	return kb
}

// parseVmRSS reads the VmRSS line (in kB) of a /proc/<pid>/status text.
func parseVmRSS(status string) (int64, error) {
	for _, line := range strings.Split(status, "\n") {
		if v, ok := strings.CutPrefix(line, "VmRSS:"); ok {
			f := strings.Fields(v)
			if len(f) == 0 {
				break
			}
			kb, err := strconv.ParseInt(f[0], 10, 64)
			if err != nil {
				return 0, fmt.Errorf("VmRSS %q: %w", v, err)
			}
			return kb, nil
		}
	}
	return 0, fmt.Errorf("VmRSS not found")
}
