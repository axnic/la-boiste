package main

import (
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"sort"
	"strings"
	"sync"
	"time"

	experiment "la-boiste/experimentations/sdk"
)

// The ADE is Orca. Over SSH, Orca deploys its Linux server (orcad, with a
// pinned Node runtime) and talks to it through an SSH port forward. The test
// does the same with the files of the installed Orca app, then drives that
// server with the real orca CLI and a one-off pairing code: no environment is
// saved in the Orca app of the user, and ~/.ssh/config is not used.

const (
	orcaRemote   = "/home/agent/.orca-remote" // deploy dir: not a volume, Orca deploys it again
	orcaUserData = "/home/agent/.orcad"       // server data: a declared volume
)

// orcaCLI is the orca CLI of the installed app; LB_E2E_ORCA_CLI overrides it.
func orcaCLI() string {
	if v := os.Getenv("LB_E2E_ORCA_CLI"); v != "" {
		return v
	}
	return "/Applications/Orca.app/Contents/Resources/bin/orca"
}

// orcaArtifacts is the orcad-artifacts dir of the app data;
// LB_E2E_ORCA_ARTIFACTS overrides it.
func orcaArtifacts() string {
	if v := os.Getenv("LB_E2E_ORCA_ARTIFACTS"); v != "" {
		return v
	}
	home, _ := os.UserHomeDir()
	return filepath.Join(home, "Library", "Application Support", "orca", "orcad-artifacts")
}

type orcaRT struct {
	port int
	pair string
	fwd  *exec.Cmd
}

var orcaStage struct {
	once sync.Once
	tgz  string
	ver  string // .version of the server
	err  error
}

// stageOrca packs the Linux server of the installed Orca app and its Node
// runtime, in the layout that orcad checks: server/ and
// runtimes/node-<sha256>/bin/node.
func stageOrca() (string, error) {
	orcaStage.once.Do(func() {
		root := orcaArtifacts()
		vers, _ := filepath.Glob(filepath.Join(root, "linux-arm64-glibc", "*", ".version"))
		archives, _ := filepath.Glob(filepath.Join(root, "node", "archives", "node-*-linux-arm64.tar.gz"))
		if len(vers) == 0 || len(archives) == 0 {
			orcaStage.err = errors.New("no Linux orcad artifact in the Orca app data: connect Orca once to an SSH host")
			return
		}
		sort.Strings(vers)
		sort.Strings(archives)
		server := filepath.Dir(vers[len(vers)-1])
		if b, err := os.ReadFile(vers[len(vers)-1]); err == nil {
			orcaStage.ver = strings.TrimSpace(string(b))
		}
		sha, err := os.ReadFile(filepath.Join(server, ".runtime-node"))
		if err != nil {
			orcaStage.err = err
			return
		}
		dir, err := os.MkdirTemp("", "lb-e2e-orca-")
		if err != nil {
			orcaStage.err = err
			return
		}
		rt := filepath.Join(dir, "orca", "runtimes", "node-"+strings.TrimSpace(string(sha)), "bin")
		for _, c := range [][]string{
			{"mkdir", "-p", rt, filepath.Join(dir, "node")},
			{"cp", "-R", server, filepath.Join(dir, "orca", "server")},
			{"tar", "-xzf", archives[len(archives)-1], "-C", filepath.Join(dir, "node"), "--strip-components", "2", "--include", "*/bin/node"},
		} {
			if out, err := exec.Command(c[0], c[1:]...).CombinedOutput(); err != nil {
				orcaStage.err = fmt.Errorf("%v: %v: %s", c, err, out)
				return
			}
		}
		if err := os.Rename(filepath.Join(dir, "node", "node"), filepath.Join(rt, "node")); err != nil {
			orcaStage.err = err
			return
		}
		orcaStage.tgz = filepath.Join(dir, "orca.tgz")
		if out, err := exec.Command("tar", "-czf", orcaStage.tgz, "-C", dir, "orca").CombinedOutput(); err != nil {
			orcaStage.err = fmt.Errorf("tar: %v: %s", err, out)
		}
	})
	return orcaStage.tgz, orcaStage.err
}

// deployOrca copies the server into the VM over SSH (scp), starts it as
// agent, and opens the SSH port forward. It returns the deploy time.
func (w *world) deployOrca(e *experiment.E) (time.Duration, error) {
	tgz, err := stageOrca()
	if err != nil {
		return 0, err
	}
	e.Log("version orcad: %s", mask(trunc(orcaStage.ver, 100)))
	if w.orca != nil {
		w.orca.close()
		w.orca = nil
	}
	start := time.Now()
	// scp of microsandbox can exit 1 at the end of a large file: the size
	// check below is the proof (seen in the spike).
	out, err := exec.Command("scp", "-F", w.f("ssh_config"), "-o", "BatchMode=yes", "-o", "LogLevel=ERROR", tgz, agentVM+":/tmp/orca.tgz").CombinedOutput()
	st, _ := os.Stat(tgz)
	e.Log("scp orca.tgz (%d bytes): err=%v out=%q", st.Size(), err, trunc(string(out), 300))
	if _, err := w.ssh(e, fmt.Sprintf("test \"$(stat -c %%s /tmp/orca.tgz)\" = %d && rm -rf %s && mkdir -p %s && tar -xzf /tmp/orca.tgz -C %s --strip-components 1 && rm /tmp/orca.tgz", st.Size(), orcaRemote, orcaRemote, orcaRemote), 3*time.Minute); err != nil {
		return 0, err
	}
	port, err := freePort()
	if err != nil {
		return 0, err
	}
	// Login shell: the server and its terminals get /etc/profile.d (SSH_AUTH_SOCK).
	// The whole background job has its fds away from the SSH channel, else
	// the session waits for it.
	startCmd := fmt.Sprintf("bash -lc '(cd %[1]s/server && ORCA_USER_DATA=%[2]s exec setsid nohup %[1]s/runtimes/node-*/bin/node orcad.js --json --port %[3]d > /tmp/orcad.out 2> /tmp/orcad.err < /dev/null) > /dev/null 2>&1 < /dev/null &'", orcaRemote, orcaUserData, port)
	if _, err := w.ssh(e, startCmd, time.Minute); err != nil {
		return 0, err
	}
	var ready struct {
		Pairing struct {
			URL string `json:"url"`
		} `json:"pairing"`
	}
	_, err = waitUntil(90*time.Second, time.Second, func() error {
		c := exec.Command("ssh", "-F", w.f("ssh_config"), "-o", "BatchMode=yes", "-o", "LogLevel=ERROR", agentVM, "grep -h orca_server_ready /tmp/orcad.out")
		b, err := c.Output()
		if err != nil {
			return fmt.Errorf("not ready: %v", err)
		}
		return json.Unmarshal(b, &ready)
	})
	if err != nil {
		tail, _ := w.ssh(e, "tail -c 1500 /tmp/orcad.err", time.Minute)
		return 0, fmt.Errorf("orcad: %v; stderr: %s", err, tail)
	}
	addValue(ready.Pairing.URL)
	if i := strings.Index(ready.Pairing.URL, "code="); i > 0 {
		addValue(ready.Pairing.URL[i+5:])
	}
	o := &orcaRT{port: port, pair: ready.Pairing.URL}
	fwd := fmt.Sprintf("127.0.0.1:%d:127.0.0.1:%d", port, port)
	o.fwd = exec.Command("ssh", "-F", w.f("ssh_config"), "-o", "BatchMode=yes", "-o", "LogLevel=ERROR", "-o", "ExitOnForwardFailure=yes", "-N", "-L", fwd, agentVM)
	if err := o.fwd.Start(); err != nil {
		return 0, err
	}
	w.orca = o
	if _, err := waitUntil(30*time.Second, time.Second, func() error {
		_, err := o.cli(e, "status")
		return err
	}); err != nil {
		return 0, fmt.Errorf("orca status over the forward: %w", err)
	}
	d := time.Since(start)
	e.Log("orca server deployed and paired in %d ms (port %d)", d.Milliseconds(), port)
	if v, err := w.ssh(e, orcaRemote+"/runtimes/node-*/bin/node --version", time.Minute); err == nil {
		e.Log("version node of orcad: %s", v)
	}
	return d, nil
}

func (o *orcaRT) close() {
	if o.fwd != nil && o.fwd.Process != nil {
		o.fwd.Process.Kill() //nolint:errcheck // cleanup
		o.fwd.Wait()         //nolint:errcheck // cleanup
	}
}

// cli runs the real orca CLI against the server of the VM. It returns the
// field result of the JSON answer.
func (o *orcaRT) cli(e *experiment.E, args ...string) (map[string]any, error) {
	args = append(args, "--pairing-code", o.pair, "--json")
	c := exec.Command(orcaCLI(), args...)
	out, err := c.Output()
	var r struct {
		OK     bool           `json:"ok"`
		Result map[string]any `json:"result"`
		Error  map[string]any `json:"error"`
	}
	jerr := json.Unmarshal(out, &r)
	e.Log("orca %s: ok=%v err=%v error=%v", strings.Join(args[:len(args)-3], " "), r.OK, err, r.Error)
	if jerr != nil {
		return nil, fmt.Errorf("orca %s: %v: %s", args[0], err, mask(trunc(string(out), 300)))
	}
	if !r.OK {
		return nil, fmt.Errorf("orca %s: %v", args[0], r.Error)
	}
	return r.Result, nil
}

// get reads a nested field of a JSON answer: get(m, "terminal", "handle").
func get(m map[string]any, path ...string) any {
	var cur any = m
	for _, p := range path {
		mm, ok := cur.(map[string]any)
		if !ok {
			return nil
		}
		cur = mm[p]
	}
	return cur
}

var termSeq int

// terminal opens a shell terminal of Orca in a worktree and returns its
// handle.
func (o *orcaRT) terminal(e *experiment.E, worktree string) (string, error) {
	r, err := o.cli(e, "terminal", "create", "--worktree", "path:"+worktree, "--title", "lb-e2e")
	if err != nil {
		return "", err
	}
	h, _ := get(r, "terminal", "handle").(string)
	if h == "" {
		return "", errors.New("terminal create: no handle")
	}
	return h, nil
}

// run types cmd in the terminal, as an agent would, and waits for its end.
// The output goes to a file in the VM, read back over SSH: the screen of a
// terminal wraps long lines. It returns the output and the exit code.
func (o *orcaRT) run(e *experiment.E, w *world, term, cmd string, timeout time.Duration) (string, int, error) {
	termSeq++
	tag := fmt.Sprintf("lbdone%d", termSeq)
	outFile := fmt.Sprintf("/tmp/lb-term-%d.out", termSeq)
	line := fmt.Sprintf("( %s ) > %s 2>&1; echo %s_$?_", cmd, outFile, tag)
	if _, err := o.cli(e, "terminal", "send", "--terminal", term, "--text", line, "--enter"); err != nil {
		return "", -1, err
	}
	re := regexp.MustCompile(tag + `_([0-9]+)_`)
	code := -1
	_, err := waitUntil(timeout, time.Second, func() error {
		r, err := o.cli(e, "terminal", "read", "--terminal", term, "--limit", "60")
		if err != nil {
			return err
		}
		tail, _ := get(r, "terminal", "tail").([]any)
		for _, l := range tail {
			s, _ := l.(string)
			if m := re.FindStringSubmatch(s); m != nil {
				fmt.Sscan(m[1], &code) //nolint:errcheck // digits only
				return nil
			}
		}
		return errors.New("still running")
	})
	if err != nil {
		return "", -1, fmt.Errorf("terminal: %q: %w", cmd, err)
	}
	out, err := w.ssh(e, "cat "+outFile+"; rm -f "+outFile, time.Minute)
	e.Log("orca terminal cmd=%q exit=%d", mask(trunc(cmd, 400)), code)
	return out, code, err
}

// waitUntil polls f every interval until it returns nil.
func waitUntil(timeout, interval time.Duration, f func() error) (time.Duration, error) {
	start := time.Now()
	var err error
	for time.Since(start) < timeout {
		if err = f(); err == nil {
			return time.Since(start), nil
		}
		time.Sleep(interval)
	}
	return time.Since(start), fmt.Errorf("after %s: %w", timeout, err)
}
