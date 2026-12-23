//go:build vm

package sandbox_test

import (
	"context"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"la-boiste/internal/config"
	"la-boiste/internal/runtime/msb"
	"la-boiste/internal/runtime/sandbox"
	"la-boiste/internal/runtime/sshagent"
	"la-boiste/internal/runtime/state"
)

// TestVMSigning runs the SSH agent filter and the git provisioning in a real
// MicroVM. The Host agent holds a declared and an other key.
//
//	go test -tags vm -run VM ./internal/runtime/sandbox
//
// The image is a plain one with git and ssh-keygen (alpine/git): no agent user.
func TestVMSigning(t *testing.T) {
	ctx := context.Background()
	dir := t.TempDir()
	sock := filepath.Join(dir, "agent.sock")

	run := func(name string, args ...string) string {
		t.Helper()

		out, err := exec.Command(name, args...).CombinedOutput()
		if err != nil {
			t.Fatalf("%s %v: %v: %s", name, args, err, out)
		}

		return string(out)
	}
	for _, k := range []string{"declared", "other"} {
		run("ssh-keygen", "-q", "-t", "ed25519", "-N", "", "-C", k, "-f", filepath.Join(dir, k))
	}

	ag := exec.Command("ssh-agent", "-D", "-a", sock)
	if err := ag.Start(); err != nil {
		t.Fatal(err)
	}
	defer ag.Process.Kill()

	for i := 0; i < 50 && func() bool {
		_, err := os.Stat(sock)

		return err != nil
	}(); i++ {
		time.Sleep(100 * time.Millisecond)
	}

	t.Setenv("SSH_AUTH_SOCK", sock)
	run("ssh-add", filepath.Join(dir, "declared"), filepath.Join(dir, "other"))

	spec := &config.Spec{Name: "host-vmtest"}
	spec.Sandbox.SSHAgent = &config.SSHAgent{Key: config.Value{From: &config.Source{File: filepath.Join(dir, "declared.pub")}}}
	spec.Sandbox.Files = map[string]config.GuestFile{"/etc/gitconfig": {
		Content: "[user]\n\tname = \"T\"\n\temail = \"t@example.org\"\n\tsigningkey = \"key::{{key}}\"\n[gpg]\n\tformat = ssh\n[commit]\n\tgpgsign = true\n",
		Values:  map[string]config.Value{"key": spec.Sandbox.SSHAgent.Key},
	}}
	sd := state.Dir(dir)

	svc := sshagent.NewService(sd, spec, nil)
	if svc == nil {
		t.Fatal("no service")
	}

	routes, err := svc.Start(ctx)
	if err != nil {
		t.Fatal(err)
	}
	defer svc.Close()

	cfg := msb.Config{Image: "alpine/git", MemoryMiB: 512, CPUs: 1, Entrypoint: []string{"sleep", "3600"}, Detached: true}
	for _, r := range routes {
		cfg.Vsock = append(cfg.Vsock, msb.Route{HostSocket: r.HostSocket, Port: r.Port})
	}

	msb.Remove(ctx, spec.Name) //nolint:errcheck // a leftover

	sb, err := msb.Create(ctx, spec.Name, cfg)
	if err != nil {
		t.Fatal(err)
	}
	defer func() { sb.Stop(ctx); msb.Remove(ctx, spec.Name) }() //nolint:errcheck // cleanup

	g := &sandbox.Guest{VM: sb}
	if err := g.InstallBinary(ctx); err != nil {
		t.Fatal(err)
	}

	if err := svc.Provision(ctx, g, true); err != nil {
		t.Fatal(err)
	}

	if err := sandbox.NewProvisioner(spec, nil, nil, "").Provision(ctx, g); err != nil {
		t.Fatal(err)
	}

	sh := func(cmd string) sandbox.Result {
		r, err := g.Exec(ctx, "export SSH_AUTH_SOCK="+sshagent.GuestSock+"; "+cmd, time.Minute)
		if err != nil {
			t.Fatal(err)
		}

		t.Logf("$ %s\n[%d] %s", cmd, r.Code, r.Out())

		return r
	}
	pub := func(k string) string {
		b, _ := os.ReadFile(filepath.Join(dir, k+".pub"))

		return string(b)
	}

	if r := sh("ssh-add -L"); r.Code != 0 || strings.Count(r.Stdout, "\n") != 1 || !strings.Contains(r.Stdout, "declared") {
		t.Errorf("ssh-add -L must list the declared key only")
	}

	if r := sh("cat /etc/gitconfig"); !strings.Contains(r.Stdout, "key::"+strings.TrimSpace(pub("declared"))) {
		t.Errorf("gitconfig has no signing key")
	}

	if r := sh("cd /tmp && git init -q r && cd r && echo a > f && git add f && git commit -q -m signed && git log --show-signature -1 | head -3 && git cat-file commit HEAD | grep -c 'BEGIN SSH SIGNATURE'"); r.Code != 0 {
		t.Errorf("a commit signed with the declared key must work")
	}
	// the key file of the other key: public part only is copied; the agent
	// refuses to sign with it.
	if err := g.WriteFile(ctx, "/tmp/other.pub", []byte(pub("other"))); err != nil {
		t.Fatal(err)
	}

	if r := sh("echo data > /tmp/d && ssh-keygen -Y sign -U -f /tmp/other.pub -n git /tmp/d"); r.Code == 0 {
		t.Errorf("signing with the other key must be refused")
	}

	if err := g.WriteFile(ctx, "/tmp/declared.pub", []byte(pub("declared"))); err != nil {
		t.Fatal(err)
	}

	if r := sh("ssh-keygen -Y sign -U -f /tmp/declared.pub -n git /tmp/d"); r.Code != 0 {
		t.Errorf("signing with the declared key must work")
	}

	if r := sh("find / -xdev \\( -name 'id_*' -o -name '*.pem' \\) 2>/dev/null | grep -v '^/etc/ssl' | head; grep -rl 'BEGIN OPENSSH PRIVATE KEY' /tmp /root /etc /home 2>/dev/null | head"); strings.TrimSpace(r.Stdout) != "" {
		t.Errorf("a private key in the MicroVM: %s", r.Stdout)
	}
}

// TestVMVolumes: a disk volume under /home/agent is given to agent at
// provision; a dir volume with an owner (as Ensure sets it for the managed
// image) belongs to agent from the start.
func TestVMVolumes(t *testing.T) {
	ctx := context.Background()
	name := "host-vmvol"
	spec := &config.Spec{Name: name}
	spec.Sandbox.Mounts = map[string]config.Volume{"/home/agent/data": {Kind: "disk", Name: "data"}}

	msb.Remove(ctx, name)               //nolint:errcheck // a leftover
	msb.RemoveVolume(ctx, name+"_data") //nolint:errcheck // a leftover

	msb.RemoveVolume(ctx, name+"_work") //nolint:errcheck // a leftover

	sb, err := msb.Create(ctx, name, msb.Config{
		Image:      "alpine:3.21",
		MemoryMiB:  256,
		Detached:   true,
		Entrypoint: []string{"sleep", "3600"},
		Mounts: map[string]msb.Mount{
			"/home/agent/data": {Volume: name + "_data", IsDisk: true, SizeMiB: 256},
			"/home/agent/work": {Volume: name + "_work", Owner: &msb.Owner{UID: sandbox.AgentUID, GID: sandbox.AgentUID}},
		},
	})
	if err != nil {
		t.Fatal(err)
	}
	defer func() {
		sb.Stop(ctx)                        //nolint:errcheck // cleanup
		msb.Remove(ctx, name)               //nolint:errcheck // cleanup
		msb.RemoveVolume(ctx, name+"_data") //nolint:errcheck // cleanup
		msb.RemoveVolume(ctx, name+"_work") //nolint:errcheck // cleanup
	}()

	g := &sandbox.Guest{VM: sb}
	if err := g.Sh(ctx, "adduser -D -u 1000 agent"); err != nil {
		t.Fatal(err)
	}

	if err := sandbox.NewProvisioner(spec, nil, nil, "").Provision(ctx, g); err != nil {
		t.Fatal(err)
	}

	r, err := g.Exec(ctx, "stat -c '%n %U' /home/agent/data /home/agent/work", time.Minute)
	if err != nil {
		t.Fatal(err)
	}

	t.Log(r.Out())

	if !strings.Contains(r.Out(), "/home/agent/data agent") || !strings.Contains(r.Out(), "/home/agent/work agent") {
		t.Errorf("volumes must belong to agent:\n%s", r.Out())
	}
}
