package diagnostic

import (
	"context"
	"fmt"
	"path/filepath"
	"strconv"
	"strings"
)

// The needs of la-boiste on the Host (README.md#requirements).
const (
	testedMsb   = "0.8.7" // the version of the SDK in go.mod
	targetedMsb = "0.8."
	gib         = 1 << 30
	smallMemory = 8 * gib  // a Mac with this memory is not known to work
	firstBuild  = 12 * gib // the free disk space for the first build
)

const (
	installMsb = "curl -fsSL https://install.microsandbox.dev | sh -s -- --version " + testedMsb
	addToPath  = `add ~/.local/bin to the PATH of your shell, then open a new terminal: `
)

// Doctor checks the Host only, not a configuration: the platform, the programs,
// the memory and the disk. Each problem has its Fix. goos and goarch are the
// platform, as in the runtime package.
func Doctor(ctx context.Context, host Host, goos, goarch string) Report {
	checks := []Check{platform(host, goos, goarch), msb(ctx, host), ssh(host), git(ctx, host, goos)}
	if goos == "darwin" {
		checks = append(checks, memory(ctx, host))
	}

	return Report{Checks: append(checks, disk(host))}
}

func platform(host Host, goos, goarch string) Check {
	c := Check{Name: "Platform", Detail: goos + " " + goarch}

	switch {
	case goos == "darwin" && goarch == "arm64":
		c.Status = Passed
	case goos == "linux" && !host.Exists("/dev/kvm"):
		c.Status = Failed
		c.Detail += ": /dev/kvm is missing, and msb needs KVM"
		c.Fix = "turn on the virtualization in the firmware, or the nested virtualization of the VM"
	case goos == "linux":
		c.Status = Warning
		c.Detail += ": not known, no MicroVM ran on Linux"
	default:
		c.Status = Failed
		c.Detail += ": not supported"
		c.Fix = "use a Mac with Apple Silicon"
	}

	return c
}

func msb(ctx context.Context, host Host) Check {
	c := Check{Name: "msb", Status: Failed}

	if _, err := host.LookPath("msb"); err != nil {
		if host.Exists(expand("~/.local/bin/msb")) {
			c.Detail = "installed in ~/.local/bin, which is not in the PATH"
			c.Fix = addToPath + docURL("cli/how-to-install.md#add-localbin-to-the-path")

			return c
		}

		c.Detail, c.Fix = "not installed", installMsb

		return c
	}

	out, err := host.Output(ctx, "msb", "--version")
	fields := strings.Fields(string(out))

	if err != nil || len(fields) == 0 {
		c.Detail, c.Fix = "msb --version does not work", installMsb

		return c
	}

	c.Detail = strings.TrimPrefix(fields[len(fields)-1], "v")
	if !hasRuntime(host) {
		c.Status = Warning
		c.Detail += ": on the PATH, but the runtime that creates the sandboxes is not in " + msbHome(host)
		c.Fix = "set MSB_PATH and MSB_LIBKRUNFW_PATH, or run: " + installMsb

		return c
	}

	if c.Detail == testedMsb {
		c.Status = Passed

		return c
	}

	c.Status = Warning
	if strings.HasPrefix(c.Detail, targetedMsb) {
		c.Detail += ": targeted, but only " + testedMsb + " is tested"
	} else {
		c.Detail += ": not known to work, " + testedMsb + " is tested"
	}

	c.Fix = "if a sandbox fails, install msb " + testedMsb + ": " + docURL("cli/how-to-install.md#update-msb")

	return c
}

func msbHome(host Host) string {
	if dir, ok := host.LookupEnv("MSB_HOME"); ok && dir != "" {
		return dir
	}

	return expand("~/.microsandbox")
}

// hasRuntime tells whether the SDK finds msb: it does not look at the PATH.
// The msb package sets MSB_PATH for a Homebrew install.
func hasRuntime(host Host) bool {
	path, ok := host.LookupEnv("MSB_PATH")

	return ok && path != "" || host.Exists(filepath.Join(msbHome(host), "bin", "msb"))
}

func ssh(host Host) Check {
	if _, err := host.LookPath("ssh"); err != nil {
		return Check{Name: "ssh", Status: Warning, Detail: "not installed: la-boiste ssh needs it", Fix: "install the OpenSSH client"}
	}

	return Check{Name: "ssh", Status: Passed, Detail: "installed"}
}

// git: on a new Mac, /usr/bin/git is only a stub that asks to install the
// developer tools. xcode-select tells it without opening that window.
func git(ctx context.Context, host Host, goos string) Check {
	path, err := host.LookPath("git")
	if err != nil {
		return Check{Name: "git", Status: Warning, Detail: "not installed: code goes in and out of the sandbox with git", Fix: "install git"}
	}

	if goos == "darwin" && path == "/usr/bin/git" {
		if _, err := host.Output(ctx, "xcode-select", "-p"); err != nil {
			return Check{Name: "git", Status: Warning, Detail: "the developer tools of macOS are not installed", Fix: "xcode-select --install"}
		}
	}

	return Check{Name: "git", Status: Passed, Detail: "installed"}
}

func memory(ctx context.Context, host Host) Check {
	out, err := host.Output(ctx, "sysctl", "-n", "hw.memsize")
	n, perr := strconv.ParseUint(strings.TrimSpace(string(out)), 10, 64)

	if err != nil || perr != nil {
		return Check{Name: "Memory", Status: Skipped, Detail: "cannot read it"}
	}

	c := Check{Name: "Memory", Status: Passed, Detail: fmt.Sprintf("%d GB", n/gib)}
	if n <= smallMemory {
		c.Status = Warning
		c.Detail += ": not known to work, a build uses 4G and a sandbox 2G"
		c.Fix = "close the other applications during the first build"
	}

	return c
}

// disk checks the disk that holds the folder of msb: images, volumes, builder.
func disk(host Host) Check {
	dir := msbHome(host)

	for !host.Exists(dir) && dir != filepath.Dir(dir) {
		dir = filepath.Dir(dir) // msb did not make its folder yet
	}

	free, err := host.FreeDisk(dir)
	if err != nil {
		return Check{Name: "Disk", Status: Skipped, Detail: "cannot read the free space of " + dir}
	}

	c := Check{Name: "Disk", Status: Passed, Detail: fmt.Sprintf("%d GB free", free/gib)}
	if free < firstBuild {
		c.Status = Warning
		c.Detail += fmt.Sprintf(": the first build needs about %d GB", firstBuild/gib)
		c.Fix = "free some space, or remove what no sandbox uses: la-boiste system prune"
	}

	return c
}
