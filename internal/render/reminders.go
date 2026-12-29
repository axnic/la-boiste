package render

import (
	"strings"

	"la-boiste/internal/config"
)

// Reminders shows what start tells a person to do: the title of each one, then
// its message in grey.
func Reminders(u *Terminal, reminders []config.Reminder) {
	if len(reminders) == 0 {
		return
	}

	p := u.Pen
	writef(u.Out, "\n %s\n", p.Bold("[+] Reminders"))

	for _, r := range reminders {
		writef(u.Out, "  %s %s\n", p.Accent("✧"), p.Bold(r.Title))

		for line := range strings.SplitSeq(strings.TrimRight(r.Message, "\n"), "\n") {
			writeln(u.Out, strings.TrimRight("        "+p.Dim(line), " "))
		}
	}
}
