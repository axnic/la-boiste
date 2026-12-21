package main

import (
	"context"
	"flag"
	"fmt"
	"os"
	"strings"

	"la-boiste/internal/daemon"
	"la-boiste/internal/state"
	"la-boiste/internal/ui"
)

type listItem struct {
	Name    string `json:"name"`
	File    string `json:"file"`
	Status  string `json:"status"` // running, stopped, starting or never-started
	Running bool   `json:"running"`
	Ready   bool   `json:"ready"`
	Sandbox string `json:"sandbox"`
	Changes int    `json:"changes"` // to apply at the next start (-1: the file is gone)
}

func list(u *ui.UI, args []string) error {
	var format string
	var quiet bool
	if _, err := parseFlags("list", args, 0, func(fs *flag.FlagSet) {
		fs.StringVar(&format, "format", "human", "")
		fs.BoolVar(&quiet, "q", false, "")
	}); err != nil {
		return err
	}
	if err := oneOf("list", "format", format, "human", "json"); err != nil {
		return err
	}
	items := []listItem{}
	for _, name := range environmentNames() {
		d, _ := state.Open(name)
		it := listItem{Name: name}
		b, _ := os.ReadFile(d.F(fileRecord))
		it.File = strings.TrimSpace(string(b))
		it.Running, _ = d.Alive()
		it.Ready = d.Exists(state.Ready)
		it.Sandbox = daemon.Status(context.Background(), name)
		switch {
		case it.Running && it.Ready:
			it.Status = "running"
		case it.Running:
			it.Status = "starting"
		case d.Exists(state.Frozen):
			it.Status = "stopped"
		default:
			it.Status = "never-started"
		}
		it.Changes = -1
		if env, err := byName(name, "status"); err == nil {
			it.Changes = len(env.statusDoc().Stale)
		}
		items = append(items, it)
	}
	switch {
	case quiet:
		for _, it := range items {
			fmt.Fprintln(u.Out, it.Name)
		}
		return nil
	case format == "json":
		return u.JSON(items)
	}
	rows := [][][2]string{{{"NAME", "1"}, {"STATUS", "1"}, {"CHANGES", "1"}, {"FILE", "1"}}}
	for _, it := range items {
		status := map[string]string{"running": "Up", "starting": "Starting", "stopped": "Stopped", "never-started": "Never started"}[it.Status]
		if it.Status == "running" {
			if env, err := byName(it.Name, "stop"); err == nil {
				status = "Up " + env.uptime()
			}
		}
		changes := [2]string{"-", "2"}
		switch {
		case it.Status == "never-started":
		case it.Changes == 0:
			changes = [2]string{"up to date", "32"}
		case it.Changes > 0:
			changes = [2]string{fmt.Sprintf("%d to apply", it.Changes), "1;33"}
		default:
			changes = [2]string{"file gone", "31"}
		}
		rows = append(rows, [][2]string{{it.Name, ""}, {status, ""}, changes, {home(it.File), ""}})
	}
	u.Table(rows)
	return nil
}
