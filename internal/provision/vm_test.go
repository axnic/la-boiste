//go:build vm

package provision

import (
	"context"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
	"time"

	ms "github.com/superradcompany/microsandbox/sdk/go"

	"la-boiste/internal/config"
	"la-boiste/internal/daemon"
	"la-boiste/internal/guestbin"
	"la-boiste/internal/sshagent"
	"la-boiste/internal/state"
)

// TestVMSigning runs the SSH agent filter and the git provisioning in a real
// MicroVM. The Host agent holds a declared and an other key.
//
//	go test -tags vm -run VM ./internal/provision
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
	for i := 0; i < 50 && func() bool { _, err := os.Stat(sock); return err != nil }(); i++ {
		time.Sleep(100 * time.Millisecond)
	}
	t.Setenv("SSH_AUTH_SOCK", sock)
	run("ssh-add", filepath.Join(dir, "declared"), filepath.Join(dir, "other"))

	spec := &config.Spec{Name: "host-vmtest"}
	spec.Sandbox.Image.Mise = &config.Mise{Git: &struct {
		Name  string        `json:"name"`
		Email string        `json:"email"`
		Sign  *config.Value `json:"sign"`
	}{Name: "T", Email: "t@example.org", Sign: &config.Value{From: &config.Source{File: filepath.Join(dir, "declared.pub")}}}}
	sd := state.Dir(dir)
	svc := sshagent.NewService(sd, spec)
	if svc == nil {
		t.Fatal("no service")
	}
	routes, err := svc.Start(ctx)
	if err != nil {
		t.Fatal(err)
	}
	defer svc.Close()
	var vr []ms.VsockRoute
	for _, r := range routes {
		vr = append(vr, ms.VsockRoute{HostSocket: r.HostSocket, Port: r.Port, SocketType: ms.VsockSocketTypeStream})
	}
	ms.RemoveSandbox(ctx, spec.Name) //nolint:errcheck // a leftover
	sb, err := ms.CreateSandbox(ctx, spec.Name, ms.WithImage("alpine/git"), ms.WithRegistryAnonymous(), ms.WithMemory(512), ms.WithCPUs(1),
		ms.WithEntrypoint("sleep", "3600"), ms.WithVsock(vr...), ms.WithDetached())
	if err != nil {
		t.Fatal(err)
	}
	defer func() { sb.Stop(ctx); sb.WaitUntilStopped(ctx); ms.RemoveSandbox(ctx, spec.Name) }() //nolint:errcheck // cleanup
	g := &daemon.Guest{SB: sb, Binary: guestbin.Binary}
	if err := g.InstallBinary(ctx); err != nil {
		t.Fatal(err)
	}
	for _, s := range []daemon.Service{svc, New(sd, spec, nil, svc)} {
		if err := s.Provision(ctx, g, true); err != nil {
			t.Fatal(err)
		}
	}
	sh := func(cmd string) daemon.Result {
		r, err := g.Exec(ctx, "export SSH_AUTH_SOCK="+sshagent.GuestSock+"; "+cmd, time.Minute)
		if err != nil {
			t.Fatal(err)
		}
		t.Logf("$ %s\n[%d] %s", cmd, r.Code, r.Out())
		return r
	}
	pub := func(k string) string { b, _ := os.ReadFile(filepath.Join(dir, k+".pub")); return string(b) }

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
// provision; a dir volume with MountOwner (as internal/daemon.options sets it
// for the managed image) belongs to agent from the start.
func TestVMVolumes(t *testing.T) {
	ctx := context.Background()
	name := "host-vmvol"
	spec := &config.Spec{Name: name}
	spec.Sandbox.Mounts = map[string]config.Volume{"/home/agent/data": {Kind: "disk", Name: "data"}}
	ms.RemoveSandbox(ctx, name)        //nolint:errcheck // a leftover
	ms.RemoveVolume(ctx, name+"_data") //nolint:errcheck
	ms.RemoveVolume(ctx, name+"_work") //nolint:errcheck
	sb, err := ms.CreateSandbox(ctx, name, ms.WithImage("alpine:3.21"), ms.WithRegistryAnonymous(), ms.WithMemory(256), ms.WithDetached(),
		ms.WithEntrypoint("sleep", "3600"),
		ms.WithMounts(map[string]ms.MountConfig{
			"/home/agent/data": ms.Mount.NamedWith(name+"_data", ms.MountOptions{}, ms.NamedVolumeOptions{Mode: ms.NamedVolumeEnsureExists, Kind: ms.VolumeKindDisk, SizeMiB: 256}),
			"/home/agent/work": ms.Mount.NamedWith(name+"_work", ms.MountOptions{Owner: &ms.MountOwner{UID: daemon.AgentUID, GID: daemon.AgentUID}}, ms.NamedVolumeOptions{Mode: ms.NamedVolumeEnsureExists, Kind: ms.VolumeKindDir}),
		}))
	if err != nil {
		t.Fatal(err)
	}
	defer func() {
		sb.Stop(ctx)                       //nolint:errcheck // cleanup
		sb.WaitUntilStopped(ctx)           //nolint:errcheck
		ms.RemoveSandbox(ctx, name)        //nolint:errcheck
		ms.RemoveVolume(ctx, name+"_data") //nolint:errcheck
		ms.RemoveVolume(ctx, name+"_work") //nolint:errcheck
	}()
	g := &daemon.Guest{SB: sb}
	if err := g.Sh(ctx, "adduser -D -u 1000 agent"); err != nil {
		t.Fatal(err)
	}
	if err := New(state.Dir(t.TempDir()), spec, nil, nil).Provision(ctx, g, true); err != nil {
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
