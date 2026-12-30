package main

import (
	"crypto/x509"
	"encoding/json"
	"encoding/pem"
	"os"
	"os/exec"
	"path/filepath"
	"testing"
	"time"

	experiment "la-boiste/experimentations/sdk"

	"la-boiste/experimentations/registryproxy/internal/proxy"
	"la-boiste/experimentations/registryproxy/internal/vm"
)

// The SDK builds its E value itself, so the experiments are tested the way
// they run: the test binary re-executes itself as an experiments program
// (LB_EXP_MODE), then the test reads the JSON results.
func TestMain(m *testing.M) {
	if os.Getenv("LB_EXP_MODE") == "" {
		os.Exit(m.Run())
	}
	experiment.Main(experiment.Config{Name: "test"})
}

// T1 needs no VM and no network.
func TestHostOnlyExperimentations(t *testing.T) {
	dir := t.TempDir()
	c := exec.Command(os.Args[0], "--id", "T1", "--results", dir)
	c.Env = append(os.Environ(), "LB_EXP_MODE=1")
	if out, err := c.CombinedOutput(); err != nil {
		t.Fatalf("run T1: %v\n%s", err, out)
	}
	b, err := os.ReadFile(filepath.Join(dir, "summary.json"))
	if err != nil {
		t.Fatal(err)
	}
	var s struct{ Experimentations []struct{ ID, Status string } }
	if err := json.Unmarshal(b, &s); err != nil {
		t.Fatal(err)
	}
	if len(s.Experimentations) != 1 || s.Experimentations[0].Status != "PASS" {
		t.Fatalf("statuses: %+v", s.Experimentations)
	}
}

// A VM trusts the CA of its proxy for its whole life.
func TestCAOutlivesVM(t *testing.T) {
	p, err := proxy.Start(proxy.Config{Logf: t.Logf})
	if err != nil {
		t.Fatal(err)
	}
	defer p.Close()
	block, _ := pem.Decode(p.CAPEM())
	c, err := x509.ParseCertificate(block.Bytes)
	if err != nil {
		t.Fatal(err)
	}
	if left := time.Until(c.NotAfter); left <= vm.MaxLifetime {
		t.Fatalf("CA valid for %s, VM maximum lifetime %s", left, vm.MaxLifetime)
	}
}

func TestResolveSeam(t *testing.T) {
	t.Setenv("LB_T3_PASSWORD", "x")
	regs, err := parseTemplate("t3.cue", gabaritSrc("T3_private-registry.cue"))
	if err != nil {
		t.Fatal(err)
	}
	rs, err := resolve(regs, map[string]string{"private": "http://127.0.0.1:1"})
	if err != nil || len(rs) != 1 || rs[0].Host != "registry.example.com" || rs[0].URL != "http://127.0.0.1:1" {
		t.Fatalf("%+v %v", rs, err)
	}
	if _, err := resolve(regs, map[string]string{"nope": "x"}); err == nil {
		t.Fatal("an unknown seam name was accepted")
	}
}
