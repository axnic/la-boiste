package environment

import (
	"context"
	"testing"

	"la-boiste/internal/config"
	"la-boiste/internal/runtime/state"
)

func TestReminders(t *testing.T) {
	once := config.Reminder{Title: "once"}
	once.On.FirstStart = true
	done := config.Reminder{Title: "done"}
	done.On.Check = "true"
	todo := config.Reminder{Title: "todo"}
	todo.On.Check = "false"

	e := &Environment{Dir: state.Dir(t.TempDir()), Spec: &config.Spec{}}
	e.Spec.Sandbox.Reminders = map[string]config.Reminder{"a": once, "b": done, "c": todo}
	check := func(_ context.Context, command string) bool { return command == "true" }

	for _, want := range [][]string{{"once", "todo"}, {"todo"}} {
		got, err := e.reminders(t.Context(), check)
		if err != nil {
			t.Fatal(err)
		}

		var titles []string
		for _, r := range got {
			titles = append(titles, r.Title)
		}

		if len(titles) != len(want) || titles[0] != want[0] || titles[len(titles)-1] != want[len(want)-1] {
			t.Errorf("got %v, want %v", titles, want)
		}
	}
}
