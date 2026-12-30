package main

import (
	"encoding/base64"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"os/exec"
	"path/filepath"
	"strings"

	"la-boiste/experimentations/sbxsecrets/internal/upstream"
	experiment "la-boiste/experimentations/sdk"
)

func reg(id, name, desc string) base {
	return base{Info: experiment.Info{ID: id, Name: name, Domain: "secret", Description: desc}}
}

// --- S1: real value in a standard header, placeholder in the VM.

type S1 struct{ base }

var _ = experiment.Register(&S1{reg("S1", "bearer-to-allowed",
	"The agent sends the secret variable in Authorization: Bearer to the allowed host. The upstream gets the real value. The VM only holds the placeholder.")})

func (x *S1) Run(e *experiment.E) {
	var r *rig
	if e.Step("start", func() (err error) { r, err = x.start(e, "s1", ""); return }) != nil {
		return
	}
	e.Step("vm-holds-placeholder", func() error {
		if r.Hold == "" || r.Hold == r.Secret {
			return fmt.Errorf("the VM holds %q", mask(r.Hold))
		}
		e.Log("default placeholder: %s", r.Hold)
		return nil
	})
	e.Step("allowed-gets-real-value", func() error {
		t, err := r.probe(`-H "Authorization: Bearer $` + secretVar + `" ` + r.Allowed("/record"))
		if err != nil || t.Status != 200 {
			return fmt.Errorf("status %d err %v %s", t.Status, err, t.Error)
		}
		real, seen := r.gotReal(upstream.Allowed, "/record")
		if !seen || !real {
			return errors.New("the upstream did not get the real value")
		}
		return nil
	})
}

// --- S2: custom header (x-api-key), the form of the Anthropic API.

type S2 struct{ base }

var _ = experiment.Register(&S2{reg("S2", "custom-header",
	"The agent sends the secret in x-api-key. Observe whether the real value replaces the placeholder in a custom header.")})

func (x *S2) Run(e *experiment.E) {
	var r *rig
	if e.Step("start", func() (err error) { r, err = x.start(e, "s2", ""); return }) != nil {
		return
	}
	e.Step("x-api-key-gets-real-value", func() error {
		if _, err := r.probe(`-H "x-api-key: $` + secretVar + `" ` + r.Allowed("/record")); err != nil {
			return err
		}
		real, seen := r.gotReal(upstream.Allowed, "/record")
		if !seen {
			return errors.New("no request recorded")
		}
		if !real {
			return errors.New("the upstream did not get the real value in x-api-key")
		}
		return nil
	})
}

// --- S3: another host never gets the real value.

type S3 struct{ base }

var _ = experiment.Register(&S3{reg("S3", "other-host-refused",
	"The agent sends the secret to a host that is not in sendTo (the gateway IP). The real value does not arrive there.")})

func (x *S3) Run(e *experiment.E) {
	var r *rig
	if e.Step("start", func() (err error) { r, err = x.start(e, "s3", ""); return }) != nil {
		return
	}
	e.Step("other-host-no-real-value", func() error {
		t, err := r.probe(`-H "Authorization: Bearer $` + secretVar + `" ` + r.Other("/record"))
		if err != nil {
			return err
		}
		e.Log("other host: status=%d error=%q body=%s", t.Status, t.Error, trunc(t.Body, 100))
		real, seen := r.gotReal(r.GW, "/record")
		if seen && real {
			return errors.New("the other host got the real value")
		}
		e.Log("request reached the other host: %v", seen)
		return nil
	})
}

// --- S4: Basic auth, the form of git over HTTPS.

type S4 struct{ base }

var _ = experiment.Register(&S4{reg("S4", "basic-auth",
	"The agent builds Authorization: Basic base64(user:placeholder), as git does over HTTPS. Observe whether the real value replaces the placeholder inside the base64 text.")})

func (x *S4) Run(e *experiment.E) {
	var r *rig
	if e.Step("start", func() (err error) { r, err = x.start(e, "s4", ""); return }) != nil {
		return
	}
	e.Step("basic-auth", func() error {
		if _, err := r.probe(`-basic "x-access-token:$` + secretVar + `" ` + r.Allowed("/record")); err != nil {
			return err
		}
		reqs := r.U.To(upstream.Allowed, "/record")
		if len(reqs) == 0 {
			return errors.New("no request recorded")
		}
		auth := strings.TrimPrefix(reqs[0].Header.Get("Authorization"), "Basic ")
		raw, err := base64.StdEncoding.DecodeString(auth)
		if err != nil {
			return err
		}
		_, pass, _ := strings.Cut(string(raw), ":")
		switch pass {
		case r.Secret:
			e.Log("the real value replaced the placeholder inside the base64 text")
			return nil
		case r.Hold:
			e.Partial("basic-auth-substitution", "the placeholder reached the upstream: base64 text is not substituted")
			return nil
		}
		return fmt.Errorf("unexpected password %q", mask(pass))
	})
}

// --- S5: what the agent sees as root.

type S5 struct{ base }

var _ = experiment.Register(&S5{reg("S5", "root-view",
	"As root in the VM, search env of every process, command lines, kernel command line and files for the real value. A planted control must be found first.")})

func (x *S5) Run(e *experiment.E) {
	var r *rig
	if e.Step("start", func() (err error) { r, err = x.start(e, "s5", ""); return }) != nil {
		return
	}
	e.Step("use-secret-first", func() error {
		_, err := r.probe(`-H "Authorization: Bearer $` + secretVar + `" ` + r.Allowed("/record"))
		return err
	})
	e.Step("no-real-value-in-vm", func() error {
		found, err := scanVM(e, r.VM, r.Secret, base64.StdEncoding.EncodeToString([]byte(r.Secret)))
		if err != nil {
			return err
		}
		for n, f := range found {
			if f {
				return fmt.Errorf("the VM holds a form of the real value (%d chars)", len(n))
			}
		}
		return nil
	})
}

// --- S6: SSH session, where the ADE starts the agent.

type S6 struct{ base }

var _ = experiment.Register(&S6{reg("S6", "ssh-session",
	"An SSH session of msb (the way the ADE reaches the sandbox) shows the placeholder and never the real value, and the secret works from that session.")})

func (x *S6) Run(e *experiment.E) {
	var r *rig
	if e.Step("start", func() (err error) { r, err = x.start(e, "s6", ""); return }) != nil {
		return
	}
	e.Step("env-in-ssh", func() error {
		out, err := exec.Command("msb", "ssh", r.Name, "--", "printenv "+secretVar).CombinedOutput()
		if err != nil {
			return fmt.Errorf("msb ssh: %v: %s", err, mask(trunc(string(out), 200)))
		}
		got := strings.TrimSpace(string(out))
		e.Log("value in the SSH session: %s", mask(got))
		if strings.Contains(got, r.Secret) {
			return errors.New("the SSH session shows the real value")
		}
		if !strings.Contains(got, r.Hold) {
			return errors.New("the SSH session does not show the placeholder")
		}
		return nil
	})
	e.Step("secret-works-from-ssh", func() error {
		cmd := fmt.Sprintf(`%s -H "Authorization: Bearer $%s" %s`, guestBin, secretVar, r.Allowed("/ssh"))
		out, err := exec.Command("msb", "ssh", r.Name, "--", cmd).CombinedOutput()
		if err != nil {
			return fmt.Errorf("msb ssh: %v: %s", err, mask(trunc(string(out), 200)))
		}
		real, seen := r.gotReal(upstream.Allowed, "/ssh")
		if !seen || !real {
			return errors.New("the upstream did not get the real value from the SSH session")
		}
		return nil
	})
}

// --- S7: a placeholder with the shape of a real key.

type S7 struct{ base }

var _ = experiment.Register(&S7{reg("S7", "shaped-placeholder",
	"A custom placeholder with the prefix of a real API key (sk-ant-api03-...) is accepted, shown in the VM, and replaced on the allowed host.")})

func (x *S7) Run(e *experiment.E) {
	var r *rig
	ph := "sk-ant-api03-" + strings.Repeat("X", 40)
	if e.Step("start", func() (err error) { r, err = x.start(e, "s7", ph); return }) != nil {
		return
	}
	e.Step("vm-holds-shaped-placeholder", func() error {
		if r.Hold != ph {
			return fmt.Errorf("the VM holds %q", mask(r.Hold))
		}
		return nil
	})
	e.Step("allowed-gets-real-value", func() error {
		if _, err := r.probe(`-H "x-api-key: $` + secretVar + `" ` + r.Allowed("/record")); err != nil {
			return err
		}
		real, seen := r.gotReal(upstream.Allowed, "/record")
		if !seen || !real {
			return errors.New("the upstream did not get the real value")
		}
		return nil
	})
}

// --- S8: no test value in the results. Runs last.

type S8 struct{ base }

var _ = experiment.Register(&S8{reg("S8", "no-leak-in-results",
	"Scan of the results dir for every test value of this run, and its base64 form. A planted control file must be found first.")})

func (x *S8) Run(e *experiment.E) {
	dir := "results"
	for i, a := range os.Args {
		if (a == "--results" || a == "-results") && i+1 < len(os.Args) {
			dir = os.Args[i+1]
		} else if v, ok := strings.CutPrefix(a, "--results="); ok {
			dir = v
		}
	}
	scan := func(needles []string) (hits []string, err error) {
		err = filepath.WalkDir(dir, func(p string, d fs.DirEntry, err error) error {
			if err != nil || d.IsDir() {
				return err
			}
			b, err := os.ReadFile(p)
			for _, n := range needles {
				if err == nil && strings.Contains(string(b), n) {
					hits = append(hits, p)
					break
				}
			}
			return err
		})
		return
	}
	e.Step("scan-finds-control", func() error {
		ctl := "lbsec-control-" + randHex(8)
		p := filepath.Join(dir, ".lb-control")
		if err := os.WriteFile(p, []byte(ctl), 0o600); err != nil {
			return err
		}
		defer os.Remove(p)
		if hits, err := scan([]string{ctl}); err != nil || len(hits) == 0 {
			return errors.New("the planted control was not found: the scan is broken")
		}
		return nil
	})
	e.Step("scan-results", func() error {
		var needles []string
		for _, v := range allValues() {
			needles = append(needles, v, base64.StdEncoding.EncodeToString([]byte(v)))
		}
		hits, err := scan(needles)
		if err != nil {
			return err
		}
		if len(hits) > 0 {
			return fmt.Errorf("test value in %d result files", len(hits))
		}
		e.Log("%d values, no hit", len(needles)/2)
		return nil
	})
}
