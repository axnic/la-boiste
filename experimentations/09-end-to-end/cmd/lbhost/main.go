// Command lbhost is the host side of the sandbox (from experiment 04, with
// the changes of experiment 09): a small stand-in for the
// la-boiste CLI. Every command takes --state DIR; DIR/config.json describes
// the VM and its services. Nothing is written outside DIR (and the state of
// microsandbox itself).
//
//	lbhost up      --state DIR   start the keeper (detached), write DIR/ssh_config
//	lbhost keeper  --state DIR   run the daemon, restart it on each exit
//	lbhost daemon  --state DIR   host sockets + proxy + filter; keep the VM running
//	lbhost connect --state DIR   ProxyCommand: revive the keeper, then SSH over stdio
//	lbhost down    --state DIR   stop keeper, daemon and VM
package main

import (
	"encoding/json"
	"errors"
	"flag"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strconv"
	"strings"
	"syscall"
	"time"
)

// Config is DIR/config.json. The template of la-boiste would give it.
type Config struct {
	VM        string `json:"vm"`
	Image     string `json:"image"`
	MemoryMiB uint32 `json:"memory_mib"`
	CPUs      uint8  `json:"cpus"`
	Guest     string `json:"guest_binary"` // lbguest for linux/arm64
	// Allow are the domains of the egress (DNS too). Empty: no egress.
	Allow  []string    `json:"allow,omitempty"`
	Mounts []MountConf `json:"mounts,omitempty"`
	// User and Identity go to ssh_config: the SSH user of the ADE, and its key
	// (authorized in microsandbox).
	User     string   `json:"user"`
	Identity string   `json:"identity"`
	Git      *GitConf `json:"git,omitempty"`
	// KnownHosts is set by loadConfig: the known_hosts file of the state dir.
	KnownHosts string `json:"-"`
	Registry   *struct {
		Port       uint32          `json:"port"`
		NoToken    bool            `json:"no_token"`
		Registries []RegistryEntry `json:"registries"`
		// Pull, when not empty, restricts the anonymous pulls to these
		// registries (opt-in). Absent or empty: any public registry, so the
		// proxy is an egress path outside Allow (registry API only).
		Pull []string `json:"pull,omitempty"`
	} `json:"registry,omitempty"`
	TCP   []TCPService `json:"tcp,omitempty"` // MCP and other TCP services
	Agent *struct {
		Port   uint32   `json:"port"`
		Source string   `json:"source"` // Unix socket of the source agent
		Allow  []string `json:"allow"`  // authorized_keys lines
	} `json:"agent,omitempty"`
}

// MountConf is one declared volume. Volume is the microsandbox name of a
// named volume; empty for an owned volume.
type MountConf struct {
	Guest   string `json:"guest"`
	Volume  string `json:"volume"`
	Kind    string `json:"kind"` // dir or disk
	SizeMiB uint32 `json:"size_mib,omitempty"`
}

// GitConf becomes /etc/gitconfig of the VM. SigningKey is a public key
// (authorized_keys line): the private key stays in the host agent.
type GitConf struct {
	Name       string `json:"name"`
	Email      string `json:"email"`
	SigningKey string `json:"signing_key,omitempty"`
}

// RegistryEntry is one configured registry. The password comes from a
// variable of the environment of `lbhost up`, never from the file.
type RegistryEntry struct {
	Host        string   `json:"host"`
	URL         string   `json:"url"`
	Username    string   `json:"username"`
	PasswordEnv string   `json:"password_env"`
	Push        []string `json:"push"`
}

// TCPService relays a vsock port to a TCP address of the host. GuestListen,
// when set, makes a guest relay listen there (HTTP clients); else the guest
// uses `lbguest stdio PORT` (stdio clients).
type TCPService struct {
	Name        string `json:"name"`
	Port        uint32 `json:"port"`
	Target      string `json:"target"`
	GuestListen string `json:"guest_listen,omitempty"`
}

type paths struct{ dir string }

func (p paths) f(n string) string { return filepath.Join(p.dir, n) }

func main() {
	if len(os.Args) < 2 {
		usage()
	}
	cmd := os.Args[1]
	fs := flag.NewFlagSet(cmd, flag.ExitOnError)
	state := fs.String("state", "", "state directory")
	wait := fs.Duration("wait", 3*time.Minute, "up, connect: wait for the daemon to be ready")
	fs.Parse(os.Args[2:]) //nolint:errcheck // ExitOnError
	if *state == "" {
		usage()
	}
	p := paths{*state}
	var err error
	switch cmd {
	case "up":
		err = up(p, *wait)
	case "keeper":
		err = keeper(p)
	case "daemon":
		err = daemon(p)
	case "connect":
		err = connect(p, *wait)
	case "down":
		err = down(p)
	default:
		usage()
	}
	if err != nil {
		fmt.Fprintf(os.Stderr, "lbhost %s: %v\n", cmd, err)
		os.Exit(1)
	}
}

func usage() {
	fmt.Fprintln(os.Stderr, "usage: lbhost up|keeper|daemon|connect|down --state DIR")
	os.Exit(2)
}

func loadConfig(p paths) (*Config, error) {
	b, err := os.ReadFile(p.f("config.json"))
	if err != nil {
		return nil, err
	}
	var c Config
	if err := json.Unmarshal(b, &c); err != nil {
		return nil, fmt.Errorf("config.json: %w", err)
	}
	c.KnownHosts = p.f("known_hosts")
	if c.VM == "" || c.Image == "" || c.Guest == "" {
		return nil, errors.New("config.json: vm, image and guest_binary are required")
	}
	return &c, nil
}

// --- Locks: a held flock means "this process is alive". No PID reuse issue.

// locks keeps the lock files open: a closed (or collected) file drops its lock.
var locks []*os.File

// lock takes the lock of path, or fails when another process holds it. The
// file stays open (and locked) for the life of the process.
func lock(path string) error {
	f, err := os.OpenFile(path, os.O_CREATE|os.O_RDWR, 0o600)
	if err != nil {
		return err
	}
	if err := syscall.Flock(int(f.Fd()), syscall.LOCK_EX|syscall.LOCK_NB); err != nil {
		f.Close()
		return fmt.Errorf("%s is held by another process", filepath.Base(path))
	}
	f.Truncate(0)                            //nolint:errcheck // the PID is information only
	f.WriteString(strconv.Itoa(os.Getpid())) //nolint:errcheck // idem
	locks = append(locks, f)
	return nil
}

// held reports whether a process holds the lock of path, and its PID.
func held(path string) (bool, int) {
	f, err := os.OpenFile(path, os.O_RDWR, 0)
	if err != nil {
		return false, 0
	}
	defer f.Close()
	if err := syscall.Flock(int(f.Fd()), syscall.LOCK_EX|syscall.LOCK_NB); err == nil {
		syscall.Flock(int(f.Fd()), syscall.LOCK_UN) //nolint:errcheck // probe only
		return false, 0
	}
	b, _ := os.ReadFile(path)
	pid, _ := strconv.Atoi(strings.TrimSpace(string(b)))
	return true, pid
}

// --- up, connect, down

// up starts the keeper in its own session when no keeper runs, and writes
// DIR/ssh_config. It never edits ~/.ssh/config.
func up(p paths, wait time.Duration) error {
	c, err := loadConfig(p)
	if err != nil {
		return err
	}
	if err := os.Chmod(p.dir, 0o700); err != nil {
		return err
	}
	exe, err := os.Executable()
	if err != nil {
		return err
	}
	user := c.User
	if user == "" {
		user = "root"
	}
	sshConf := fmt.Sprintf("Host %s\n  User %s\n  ProxyCommand %q connect --state %q\n  UserKnownHostsFile %q\n  StrictHostKeyChecking accept-new\n",
		c.VM, user, exe, p.dir, p.f("known_hosts"))
	if c.Identity != "" {
		sshConf += fmt.Sprintf("  IdentityFile %q\n  IdentitiesOnly yes\n", c.Identity)
	}
	if err := os.WriteFile(p.f("ssh_config"), []byte(sshConf), 0o600); err != nil {
		return err
	}
	if ok, _ := held(p.f("keeper.lock")); !ok {
		if err := spawnKeeper(p, exe); err != nil {
			return err
		}
	}
	return waitReady(p, wait)
}

func spawnKeeper(p paths, exe string) error {
	log, err := os.OpenFile(p.f("keeper.log"), os.O_CREATE|os.O_WRONLY|os.O_APPEND, 0o600)
	if err != nil {
		return err
	}
	defer log.Close()
	cmd := exec.Command(exe, "keeper", "--state", p.dir)
	cmd.Stdout, cmd.Stderr = log, log
	cmd.SysProcAttr = &syscall.SysProcAttr{Setsid: true} // own session: no terminal, no signal of the caller
	if err := cmd.Start(); err != nil {
		return err
	}
	return cmd.Process.Release()
}

// waitReady waits for DIR/ready, which the daemon writes once the VM and the
// services are up.
func waitReady(p paths, wait time.Duration) error {
	for start := time.Now(); time.Since(start) < wait; time.Sleep(200 * time.Millisecond) {
		if _, err := os.Stat(p.f("ready")); err == nil {
			if ok, _ := held(p.f("daemon.lock")); ok {
				return nil
			}
		}
	}
	return fmt.Errorf("daemon not ready after %s (see %s)", wait, p.f("keeper.log"))
}

// connect is the ProxyCommand: it revives the keeper when it is dead, then
// becomes `msb ssh serve --stdio VM` (stdin and stdout are the SSH transport).
func connect(p paths, wait time.Duration) error {
	if err := up(p, wait); err != nil {
		return err
	}
	c, err := loadConfig(p)
	if err != nil {
		return err
	}
	msb, err := exec.LookPath("msb")
	if err != nil {
		return err
	}
	return syscall.Exec(msb, []string{"msb", "ssh", "serve", "--stdio", c.VM}, os.Environ())
}

// down stops the keeper, then the daemon, then the VM. It is the only stop
// path: a VM stopped any other way is started again by the daemon.
func down(p paths) error {
	c, err := loadConfig(p)
	if err != nil {
		return err
	}
	for _, l := range []string{"keeper.lock", "daemon.lock"} {
		if err := stopHolder(p.f(l)); err != nil {
			return err
		}
		os.Remove(p.f(l)) // free: no process holds it
	}
	return stopVM(c.VM)
}

// stopHolder sends SIGTERM to the holder of a lock, then SIGKILL after 15 s.
func stopHolder(path string) error {
	ok, pid := held(path)
	if !ok || pid <= 0 {
		return nil
	}
	syscall.Kill(pid, syscall.SIGTERM) //nolint:errcheck // checked below
	for start := time.Now(); time.Since(start) < 15*time.Second; time.Sleep(100 * time.Millisecond) {
		if ok, _ := held(path); !ok {
			return nil
		}
	}
	syscall.Kill(pid, syscall.SIGKILL) //nolint:errcheck // last resort
	time.Sleep(500 * time.Millisecond)
	if ok, _ := held(path); ok {
		return fmt.Errorf("%s: process %d does not stop", filepath.Base(path), pid)
	}
	return nil
}
