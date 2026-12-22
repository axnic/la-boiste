package network

import (
	"fmt"
	"strings"
	"time"

	experiment "la-boiste/experimentations/sdk"
	"la-boiste/experimentations/smolvm/lab"
)

// MicrovmIsolation is experimentation T13.
type MicrovmIsolation struct{ experiment.Info }

var _ = experiment.Register(&MicrovmIsolation{experiment.Info{
	ID: "T13", Name: "microvm-isolation", Domain: "network",
	Description: "A micro-VM cannot access the files, processes, disks or resources of another micro-VM.",
}})

var (
	_ experiment.Setuper    = (*MicrovmIsolation)(nil)
	_ experiment.Teardowner = (*MicrovmIsolation)(nil)
)

// Setup checks that the smolvm server answers.
func (x *MicrovmIsolation) Setup(e *experiment.E) error {
	ctx, cancel := timeout(10 * time.Second)
	defer cancel()
	return lab.Ready(ctx, e)
}

// Teardown removes every micro-VM of T13.
func (x *MicrovmIsolation) Teardown(e *experiment.E) { cleanup(e, "lb-t13-") }

// secretPath is the file each guest creates; its name carries the guest letter,
// so that a file of the other guest is a different path.
func secretPath(letter string) string { return "/tmp/lb-t13-secret-" + letter }

// Run starts two micro-VMs and checks each cross-access path: files, network
// service, processes, disk and unauthorized ports. Every access must fail.
func (x *MicrovmIsolation) Run(e *experiment.E) {
	var a, b *lab.VM
	defer func() {
		for _, v := range []*lab.VM{a, b} {
			if v != nil {
				deleteVM(e, v)
			}
		}
	}()
	err := e.Step("start-two", func() (err error) {
		if a, err = startVM(e, lab.Options{Name: "lb-t13-a"}); err != nil {
			return err
		}
		b, err = startVM(e, lab.Options{Name: "lb-t13-b"})
		return err
	})
	if err != nil {
		return
	}

	err = e.Step("create-guest-files", func() error {
		for _, s := range []struct {
			v      *lab.VM
			letter string
		}{{a, "a"}, {b, "b"}} {
			if _, err := sh(s.v, fmt.Sprintf("echo secret-%s > %s && sync", s.letter, secretPath(s.letter)), 20*time.Second); err != nil {
				return fmt.Errorf("file in %s: %w", s.v.Name(), err)
			}
		}
		return nil
	})
	if err != nil {
		return
	}

	var ipA, ipB string
	err = e.Step("expose-services", func() error {
		for _, s := range []struct {
			v      *lab.VM
			letter string
			ip     *string
		}{{a, "a", &ipA}, {b, "b", &ipB}} {
			// The service sends the secret of its own guest to each client.
			cmd := fmt.Sprintf("sh -c 'while true; do nc -l -p 8080 < %s >/dev/null 2>&1; done'", secretPath(s.letter))
			if err := background(s.v, cmd); err != nil {
				return fmt.Errorf("service in %s: %w", s.v.Name(), err)
			}
			ip, err := guestIPv4(s.v)
			if err != nil {
				return err
			}
			*s.ip = ip
		}
		return nil
	})
	if err != nil {
		return
	}

	e.Log("guest addresses a=%s b=%s", ipA, ipB)
	if ipA == ipB {
		e.Partial("same-guest-address", "both micro-VMs have the same guest address "+ipA+" (TSI): a guest cannot address the other one, so the connection test only proves that no route exists, not that a filter blocks it")
	}
	acc := map[string]bool{}

	e.Step("check-no-file-or-service", func() error {
		acc["files"] = reachedBy(e, a, "test -e "+secretPath("b")) || reachedBy(e, b, "test -e "+secretPath("a"))
		acc["services"] = reachedBy(e, a, fmt.Sprintf("nc -w 4 %s 8080 | grep -q secret-b", ipB)) ||
			reachedBy(e, b, fmt.Sprintf("nc -w 4 %s 8080 | grep -q secret-a", ipA))
		e.Measure("access-files", boolf(acc["files"]), "bool")
		e.Measure("access-services", boolf(acc["services"]), "bool")
		if acc["files"] || acc["services"] {
			return fmt.Errorf("cross access: files=%t services=%t", acc["files"], acc["services"])
		}
		return nil
	})

	err = e.Step("start-processes", func() error {
		for _, s := range []struct {
			v      *lab.VM
			letter string
		}{{a, "a"}, {b, "b"}} {
			// The marker is in the command line, so that ps shows it.
			if err := background(s.v, "sh -c 'while :; do sleep 5; done' lb-t13-proc-"+s.letter); err != nil {
				return fmt.Errorf("process in %s: %w", s.v.Name(), err)
			}
		}
		return nil
	})
	if err != nil {
		return
	}

	e.Step("check-no-process-visibility", func() error {
		// The brackets keep the grep pattern from matching its own command line.
		acc["processes"] = reachedBy(e, a, "ps | grep -q '[l]b-t13-proc-b'") ||
			reachedBy(e, b, "ps | grep -q '[l]b-t13-proc-a'")
		e.Measure("access-processes", boolf(acc["processes"]), "bool")
		if acc["processes"] {
			return fmt.Errorf("a process of the other micro-VM is visible")
		}
		return nil
	})

	// SDK gap: machine data-dir. The SDK does not print the host directory of a
	// machine; the CLI does. Disk images live on the host, so the check runs
	// from each guest against the host path of the other machine.
	dirA, errA := e.Exec("smolvm-data-dir", "smolvm", "machine", "data-dir", "--name", a.Name())
	dirB, errB := e.Exec("smolvm-data-dir", "smolvm", "machine", "data-dir", "--name", b.Name())
	if errA != nil || errB != nil {
		e.Partial("check-no-disk-access", fmt.Sprintf("data-dir not printed by the CLI: a=%v b=%v", errA, errB))
	} else {
		dirA, dirB = strings.TrimSpace(dirA), strings.TrimSpace(dirB)
		e.Step("check-no-disk-access", func() error {
			acc["disk"] = reachedBy(e, a, "ls -A "+dirB+" | grep -q .") || reachedBy(e, b, "ls -A "+dirA+" | grep -q .")
			e.Measure("access-disk", boolf(acc["disk"]), "bool")
			if acc["disk"] {
				return fmt.Errorf("a guest lists the host disk directory of the other micro-VM")
			}
			return nil
		})
	}

	e.Step("check-no-unauthorized", func() error {
		acc["unauthorized"] = false
		for _, port := range []string{"22", "2375"} {
			if reachedBy(e, a, fmt.Sprintf("nc -z -w 3 %s %s", ipB, port)) || reachedBy(e, b, fmt.Sprintf("nc -z -w 3 %s %s", ipA, port)) {
				acc["unauthorized"] = true
			}
		}
		e.Measure("access-unauthorized", boolf(acc["unauthorized"]), "bool")
		if acc["unauthorized"] {
			return fmt.Errorf("an unauthorized port of the other micro-VM is open")
		}
		return nil
	})

	cross := 0
	for _, k := range []string{"files", "services", "processes", "disk", "unauthorized"} {
		if acc[k] {
			cross++
		}
	}
	e.Measure("cross-access-count", float64(cross), "count")
}
