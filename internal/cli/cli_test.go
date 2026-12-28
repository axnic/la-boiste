package cli

import (
	"bytes"
	"errors"
	"io"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/spf13/pflag"

	"la-boiste/internal/render"
)

// The commands, aliases, flags and positional arguments of the command line,
// frozen: a change of one of them is a change of the interface.
func TestCommandTree(t *testing.T) {
	type fl struct {
		name, short, def string
		enum             []string // a choice: its values
	}

	format := func(vs ...string) fl { return fl{"format", "", "human", vs} }

	name := 1 // [NAME]
	for _, c := range []struct {
		path    string
		aliases []string
		maxArgs int // -1: any number
		flags   []fl
	}{
		{"", nil, -1, []fl{{"config", "c", "", nil}, {"color", "", "auto", []string{"auto", "always", "never"}}}},
		{"init", nil, 1, []fl{{"agent", "", "[claude]", nil}, {"lang", "", "[]", nil}, {"git-provider", "", "[github]", nil}, {"preset", "", "[]", nil}, {"ade", "", "[]", nil}, {"ide", "", "[]", nil}, {"name", "", "", nil}}},
		{"onboarding", nil, -1, nil},
		{"doctor", nil, 0, nil},
		{"start", nil, name, []fl{{"skip-build", "", "false", nil}}},
		{"stop", nil, name, nil},
		{"rebuild", nil, name, []fl{{"no-cache", "", "false", nil}}},
		{"build", nil, name, []fl{{"all", "", "false", nil}, {"no-cache", "", "false", nil}}},
		{"remove", []string{"rm"}, name, nil},
		{"list", []string{"ls"}, 0, []fl{format("human", "json"), {"quiet", "q", "false", nil}}},
		{"status", nil, name, []fl{format("human", "json")}},
		{"plan", nil, name, []fl{format("human", "mermaid", "html"), {"dark", "", "false", nil}, {"light", "", "false", nil}, {"all", "", "false", nil}}},
		{"check", nil, 0, nil},
		{"logs", nil, -1, nil},
		{"ssh", nil, -1, nil},
		{"lock", nil, 0, []fl{{"update", "", "false", nil}}},
		{"volume", []string{"vol"}, -1, nil},
		{"volume ls", []string{"list"}, 0, []fl{format("human", "json"), {"sort", "", "name", []string{"name", "size", "date"}}, {"quiet", "q", "false", nil}}},
		{"volume rm", []string{"remove"}, -1, []fl{{"yes", "y", "false", nil}}},
		{"volume prune", nil, -1, []fl{{"yes", "y", "false", nil}}},
		{"image", nil, -1, nil},
		{"image ls", []string{"list"}, 0, []fl{format("human", "json"), {"sort", "", "name", []string{"name", "size", "date"}}, {"quiet", "q", "false", nil}}},
		{"image rm", []string{"remove"}, -1, nil},
		{"image prune", nil, -1, nil},
		{"system", nil, -1, nil},
		{"system df", nil, 0, []fl{format("human", "json")}},
		{"system prune", nil, 0, []fl{{"volumes", "", "false", nil}, {"yes", "y", "false", nil}}},
		{"connect", nil, -1, nil},
		{"daemon", nil, -1, nil},
	} {
		root := newRoot(newApp(strings.NewReader(""), io.Discard, io.Discard))

		cmd, rest, err := root.Find(strings.Fields(c.path))
		if err != nil || len(rest) != 0 || cmd.CommandPath() != strings.TrimSpace("la-boiste "+c.path) {
			t.Errorf("%q: found %q, rest %q, %v", c.path, cmd.CommandPath(), rest, err)

			continue
		}

		if !slices.Equal(cmd.Aliases, c.aliases) {
			t.Errorf("%q: aliases %q, want %q", c.path, cmd.Aliases, c.aliases)
		}

		var got []string

		cmd.LocalNonPersistentFlags().VisitAll(func(f *pflag.Flag) { got = append(got, f.Name) })

		if c.path == "" {
			root.PersistentFlags().VisitAll(func(f *pflag.Flag) { got = append(got, f.Name) })
		}

		got = slices.DeleteFunc(got, func(n string) bool { return n == "help" })
		if len(got) != len(c.flags) {
			t.Errorf("%q: flags %q, want %d", c.path, got, len(c.flags))
		}

		for _, w := range c.flags {
			f := cmd.Flag(w.name)
			if f == nil {
				t.Errorf("%q: no --%s", c.path, w.name)

				continue
			}

			if f.Shorthand != w.short || f.DefValue != w.def {
				t.Errorf("%q --%s: short %q default %q, want %q %q", c.path, w.name, f.Shorthand, f.DefValue, w.short, w.def)
			}

			if ch, ok := f.Value.(*choice); ok != (w.enum != nil) || ok && !slices.Equal(ch.allowed, w.enum) {
				t.Errorf("%q --%s: values %v, want %v", c.path, w.name, f.Value, w.enum)
			}
		}

		if c.maxArgs >= 0 && !cmd.DisableFlagParsing {
			if err := cmd.Args(cmd, make([]string, c.maxArgs)); err != nil {
				t.Errorf("%q: %d arguments refused: %v", c.path, c.maxArgs, err)
			}

			if err := cmd.Args(cmd, make([]string, c.maxArgs+1)); err == nil {
				t.Errorf("%q: %d arguments accepted", c.path, c.maxArgs+1)
			}
		}
	}
}

// runIn runs the command line in an empty folder, with no environment on the Host.
func runIn(t *testing.T, args ...string) (code int, stdout, stderr string) {
	t.Helper()

	return runWith(t, nil, args...)
}

// runWith runs the command line in a folder with the Boistefile.cue cfg (none
// if nil), with no environment on the Host.
func runWith(t *testing.T, cfg []byte, args ...string) (code int, stdout, stderr string) {
	t.Helper()

	dir := t.TempDir()
	if cfg != nil {
		if err := os.WriteFile(filepath.Join(dir, "Boistefile.cue"), cfg, 0o600); err != nil {
			t.Fatal(err)
		}
	}

	t.Chdir(dir)
	t.Setenv("HOME", t.TempDir())
	t.Setenv("XDG_RUNTIME_DIR", t.TempDir())

	var out, errOut bytes.Buffer

	code = Main(args, strings.NewReader(""), &out, &errOut)

	return code, out.String(), errOut.String()
}

// Each kind of error has its exit code, and the errors of the command line have
// the layout of clap: error, tip, usage.
func TestExitCodes(t *testing.T) {
	u := render.New(new(bytes.Buffer), new(bytes.Buffer), "never")
	for _, c := range []struct {
		err  error
		code int
	}{
		{cliError("x", "", ""), 1},
		{usageErr("la-boiste", "x", "", ""), 2},
		{badUsage("x"), 2},
		{silent(), 1},
		{&needsUserError{render.Validation{Command: "start"}}, 3},
		{errors.New("x"), 1},
	} {
		if got := report(u, c.err); got != c.code {
			t.Errorf("%T: exit code %d, want %d", c.err, got, c.code)
		}
	}

	for _, c := range []struct {
		args  []string
		code  int
		wants []string
	}{
		{nil, 2, []string{"Usage:"}},
		{[]string{"satus"}, 2, []string{"error: unrecognized subcommand 'satus'", "tip: a similar subcommand exists: 'status'", "Usage: la-boiste [OPTIONS] <COMMAND>"}},
		{[]string{"plan", "--bogus"}, 2, []string{"error: unexpected argument '--bogus' found", "Usage: la-boiste plan [NAME] [OPTIONS]", "For more information, try '--help'."}},
		{[]string{"list", "--formt", "json"}, 2, []string{"tip: a similar argument exists: '--format'"}},
		{[]string{"list", "--format", "jsn"}, 2, []string{"error: invalid value 'jsn' for '--format <FORMAT>'", "[possible values: human, json]", "tip: a similar value exists: 'json'"}},
		{[]string{"--color", "bogus", "list"}, 2, []string{"error: invalid value for '--color <WHEN>'"}},
		{[]string{"list", "--format"}, 2, []string{"error: flag needs an argument: -format"}},
		{[]string{"check", "extra"}, 2, []string{"error: unexpected argument 'extra' found", "Usage: la-boiste check"}},
		{[]string{"volume"}, 2, []string{"error: a subcommand is required: ls, rm or prune"}},
		{[]string{"volume", "lss"}, 2, []string{"tip: a similar subcommand exists: 'ls'"}},
		{[]string{"plan", "x", "-c", "f.cue"}, 2, []string{"error: a name and --config together: give one"}},
		{[]string{"status"}, 1, []string{"error: no Boistefile or Boistefile.cue in this folder", "tip: go to the folder"}},
		{[]string{"stop", "nosuch"}, 2, []string{"error: no sandbox named 'nosuch'", "la-boiste list shows the sandboxes", "Usage: la-boiste stop [NAME]"}},
		{[]string{"start", "nosuch"}, 2, []string{"error: no sandbox named 'nosuch'", "Usage: la-boiste start"}},
		{[]string{"remove", "nosuch"}, 2, []string{"error: no sandbox named 'nosuch'", "Usage: la-boiste remove"}},
		{[]string{"status", "nosuch"}, 2, []string{"error: no sandbox named 'nosuch'", "Usage: la-boiste status"}},
		{[]string{"rebuild", "nosuch"}, 2, []string{"error: no sandbox named 'nosuch'", "Usage: la-boiste rebuild"}},
		{[]string{"build", "nosuch"}, 2, []string{"error: no sandbox named 'nosuch'", "Usage: la-boiste build"}},
		{[]string{"plan", "nosuch"}, 2, []string{"error: no sandbox named 'nosuch'", "Usage: la-boiste plan"}},
		{[]string{"logs", "nosuch"}, 2, []string{"error: no sandbox named 'nosuch'", "Usage: la-boiste logs"}},
		{[]string{"ssh", "nosuch"}, 2, []string{"error: no sandbox named 'nosuch'", "Usage: la-boiste ssh"}},
		{[]string{"lock", "nosuch"}, 2, []string{"error: unexpected argument 'nosuch' found"}}, // lock takes no name
	} {
		t.Run(strings.Join(c.args, " "), func(t *testing.T) {
			code, out, errOut := runIn(t, c.args...)
			if code != c.code {
				t.Errorf("exit code %d, want %d\n%s", code, c.code, errOut)
			}

			if out != "" {
				t.Errorf("stdout %q", out)
			}

			for _, w := range c.wants {
				if !strings.Contains(errOut, w) {
					t.Errorf("missing %q in\n%s", w, errOut)
				}
			}
		})
	}
	// --help writes on the standard output, for every command.
	for _, args := range [][]string{{"--help"}, {"help"}, {"plan", "-h"}, {"volume", "rm", "--help"}, {"ssh", "x", "--help"}, {"logs", "-h"}} {
		t.Run(strings.Join(args, " "), func(t *testing.T) {
			if code, out, errOut := runIn(t, args...); code != 0 || !strings.Contains(out, "Usage:") || errOut != "" {
				t.Errorf("exit code %d, stdout %q, stderr %q", code, out, errOut)
			}
		})
	}
}

// --version writes the version on the standard output.
func TestVersion(t *testing.T) {
	defer func(v string) { Version = v }(Version)

	Version = "v1.2.3"

	if code, out, errOut := runIn(t, "--version"); code != 0 || out != "la-boiste version v1.2.3\n" || errOut != "" {
		t.Errorf("exit code %d, stdout %q, stderr %q", code, out, errOut)
	}
}

// The help of a flag with a short form shows the long name too.
func TestFlagHelp(t *testing.T) {
	for _, c := range []struct {
		args []string
		want string
	}{
		{[]string{"list", "--help"}, "-q, --quiet"},
		{[]string{"volume", "ls", "--help"}, "-q, --quiet"},
		{[]string{"image", "ls", "--help"}, "-q, --quiet"},
		{[]string{"volume", "rm", "--help"}, "-y, --yes"},
		{[]string{"volume", "prune", "--help"}, "-y, --yes"},
	} {
		t.Run(strings.Join(c.args, " "), func(t *testing.T) {
			if code, out, _ := runIn(t, c.args...); code != 0 || !strings.Contains(out, c.want) {
				t.Errorf("exit code %d, %q not in\n%s", code, c.want, out)
			}
		})
	}
}

// --allow-<id> is taken by start, build and rebuild only; the other commands
// refuse it as any unknown flag.
func TestAllowFlags(t *testing.T) {
	for _, cmd := range []string{"start", "build", "rebuild"} {
		code, _, errOut := runIn(t, cmd, "--allow-0123456789abcdef", "-allow-fedcba9876543210")
		if code != 1 || !strings.Contains(errOut, "no Boistefile") {
			t.Errorf("%s: exit code %d: the flags must pass, and the Boistefile be missing:\n%s", cmd, code, errOut)
		}

		if code, _, errOut := runIn(t, cmd, "--allow-yes"); code != 2 || !strings.Contains(errOut, "'--allow-yes'") {
			t.Errorf("%s --allow-yes: exit code %d\n%s", cmd, code, errOut)
		}
	}

	if code, _, _ := runIn(t, "plan", "--allow-0123456789abcdef"); code != 2 {
		t.Errorf("plan --allow-<id>: exit code %d", code)
	}
}

// The commands that need no MicroVM, on a real configuration. start has no
// terminal: it lists the changes to validate and exits with code 3.
func TestCommandsOnConfig(t *testing.T) {
	cfg, err := os.ReadFile("../../examples/smoke/Boistefile.cue")
	if err != nil {
		t.Fatal(err)
	}

	t.Setenv("LB_AGENT", "1") // the message to the user depends on an agent, not on the CI

	for _, c := range []struct {
		args       []string
		code       int
		out, inErr string // in the standard output, in the standard error
	}{
		{[]string{"plan"}, 0, `+ volume "work"`, ""},
		{[]string{"plan", "--all"}, 0, `+ volume "work"`, ""},
		{[]string{"plan", "--format", "mermaid"}, 0, "flowchart", ""},
		{[]string{"plan", "--dark"}, 2, "", "'--dark' and '--light' draw a diagram"},
		{[]string{"plan", "--dark", "--light"}, 2, "", "--dark and --light exclude each other"},
		{[]string{"status", "--format", "json"}, 0, `"name": "mvp"`, ""},
		{[]string{"lock"}, 0, "no knownHosts in the file", ""},
		{[]string{"list", "--format", "json"}, 0, "[]", ""},
		{[]string{"list", "-q"}, 0, "", ""},
		{[]string{"list", "--quiet"}, 0, "", ""},
		{[]string{"start"}, 3, "", "need the validation of the user"},
		{[]string{"rebuild", "--allow-0123456789abcdef"}, 3, "", "need the validation of the user"},
	} {
		t.Run(strings.Join(c.args, " "), func(t *testing.T) {
			code, out, errOut := runWith(t, cfg, c.args...)
			if code != c.code || !strings.Contains(out, c.out) || !strings.Contains(errOut, c.inErr) {
				t.Errorf("exit code %d\nstdout:\n%s\nstderr:\n%s", code, out, errOut)
			}
		})
	}
}
