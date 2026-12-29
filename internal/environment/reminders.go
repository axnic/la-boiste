package environment

import (
	"context"
	"encoding/json"
	"maps"
	"os/exec"
	"slices"
	"time"

	"la-boiste/internal/config"
	"la-boiste/internal/runtime/state"
	"la-boiste/internal/sh"
)

const checkTimeout = 30 * time.Second

// Reminders is the reminders that start shows, in the order of their names. A
// check runs in the sandbox, which must run. A firstStart reminder is given one
// time: the state directory records it.
func (e *Environment) Reminders(ctx context.Context) ([]config.Reminder, error) {
	return e.reminders(ctx, e.checkInSandbox)
}

func (e *Environment) reminders(ctx context.Context, check func(context.Context, string) bool) ([]config.Reminder, error) {
	shown := map[string]bool{}
	if data, err := e.Dir.Read(state.Reminded); err == nil {
		_ = json.Unmarshal([]byte(data), &shown) // a broken file: they show again
	}

	var out []config.Reminder

	first := false

	for _, name := range slices.Sorted(maps.Keys(e.Spec.Sandbox.Reminders)) {
		r := e.Spec.Sandbox.Reminders[name]

		switch {
		case r.On.FirstStart:
			if shown[name] {
				continue
			}

			shown[name], first = true, true
		case check(ctx, r.On.Check):
			continue
		}

		out = append(out, r)
	}

	if !first {
		return out, nil
	}

	data, err := json.Marshal(shown)
	if err != nil {
		return out, err
	}

	return out, e.Dir.WriteFile(state.Reminded, data)
}

// checkInSandbox runs command through ssh, in the login shell of the user of
// the sandbox so that it finds the tools of its profile, and tells whether it
// succeeded. Nothing of its output shows.
func (e *Environment) checkInSandbox(ctx context.Context, command string) bool {
	ctx, cancel := context.WithTimeout(ctx, checkTimeout)
	defer cancel()

	//nolint:gosec // the command is the one of the Boistefile, it runs in the sandbox
	return exec.CommandContext(ctx, "ssh", "-F", e.Dir.Path(state.SSHConfig), "-n", "-T", e.Spec.Name,
		`exec "${SHELL:-sh}" -lic `+sh.Quote(command)).Run() == nil
}
