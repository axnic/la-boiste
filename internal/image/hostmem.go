package image

import (
	"bufio"
	"bytes"
	"context"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"runtime"
	"strconv"
	"strings"
	"time"
)

const (
	memMargin   = 1 << 30 // free memory that the Host keeps beyond the builder VM
	memPoll     = 2 * time.Second
	memLogEvery = 30 * time.Second
	memTimeout  = 10 * time.Minute
)

// availableMemory returns the memory of the Host that a new VM can use, in
// bytes. It returns an error on an OS that it does not know.
func availableMemory() (uint64, error) {
	switch runtime.GOOS {
	case "linux":
		raw, err := os.ReadFile("/proc/meminfo")
		if err != nil {
			return 0, err
		}

		return parseMemInfo(raw)
	case "darwin":
		out, err := exec.CommandContext(context.Background(), "vm_stat").Output()
		if err != nil {
			return 0, err
		}

		return parseVMStat(out)
	}

	return 0, fmt.Errorf("available memory: %s is not supported", runtime.GOOS)
}

// parseMemInfo reads MemAvailable (in kB) of /proc/meminfo.
func parseMemInfo(raw []byte) (uint64, error) {
	for l := range strings.SplitSeq(string(raw), "\n") {
		if f := strings.Fields(l); len(f) >= 2 && f[0] == "MemAvailable:" {
			kb, err := strconv.ParseUint(f[1], 10, 64)

			return kb << 10, err
		}
	}

	return 0, errors.New("available memory: no MemAvailable in /proc/meminfo")
}

// parseVMStat sums the free, inactive, speculative and purgeable pages of the
// output of vm_stat, times the page size of its first line.
func parseVMStat(raw []byte) (uint64, error) {
	sc := bufio.NewScanner(bytes.NewReader(raw))
	if !sc.Scan() {
		return 0, errors.New("available memory: vm_stat gave no output")
	}

	_, rest, _ := strings.Cut(sc.Text(), "page size of ")

	size, err := strconv.ParseUint(strings.Fields(rest + " ")[0], 10, 64)
	if err != nil {
		return 0, fmt.Errorf("available memory: page size: %w", err)
	}

	var pages uint64

	for sc.Scan() {
		k, v, _ := strings.Cut(sc.Text(), ":")
		switch k {
		case "Pages free", "Pages inactive", "Pages speculative", "Pages purgeable":
			n, err := strconv.ParseUint(strings.TrimSuffix(strings.TrimSpace(v), "."), 10, 64)
			if err != nil {
				return 0, fmt.Errorf("available memory: %s: %w", k, err)
			}

			pages += n
		}
	}

	return pages * size, nil
}

// waitMemory waits until probe gives at least need bytes. It goes on at once
// when probe fails, and after timeout: a build never waits for ever. It
// returns the time that it waited, or ctx.Err().
func waitMemory(ctx context.Context, need uint64, probe func() (uint64, error), logf func(string, ...any), poll, timeout time.Duration) (time.Duration, error) {
	start := time.Now()

	var lastLog time.Time

	for {
		have, err := probe()
		if err != nil || have >= need {
			return time.Since(start), nil
		}

		if time.Since(start) >= timeout {
			logf("builder: still short of memory, starting anyway")

			return time.Since(start), nil
		}

		if lastLog.IsZero() || time.Since(lastLog) >= memLogEvery {
			logf("builder: the Host has %.1f GiB available, waiting for %.1f GiB", float64(have)/(1<<30), float64(need)/(1<<30))

			lastLog = time.Now()
		}

		select {
		case <-ctx.Done():
			return time.Since(start), ctx.Err()
		case <-time.After(poll):
		}
	}
}
