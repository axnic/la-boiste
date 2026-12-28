package cli

import (
	"os/exec"
	"slices"
	"strings"
	"testing"
)

// Each argument after "--" reaches the remote command as one word: ssh joins
// the words with spaces, and the sandbox runs the result with sh -c.
func TestSSHArgv(t *testing.T) {
	head := []string{"ssh", "-F", "cfg", "env"}

	for _, tt := range []struct {
		name string
		args []string
		want []string
	}{
		{"shell", nil, head},
		{"shell after --", []string{"--"}, append(head, "--")},
		{"options of ssh", []string{"-L", "8080:localhost:8080"}, append(head, "-L", "8080:localhost:8080")},
		{"command", []string{"-v", "--", "zsh", "-lic", "echo a b"}, append(head, "-v", "--", `'zsh' '-lic' 'echo a b'`)},
		{"quote in an argument", []string{"--", "echo", "it's"}, append(head, "--", `'echo' 'it'\''s'`)},
	} {
		t.Run(tt.name, func(t *testing.T) {
			if got := sshArgv("cfg", "env", tt.args); !slices.Equal(got, tt.want) {
				t.Errorf("sshArgv(%q) = %q; want %q", tt.args, got, tt.want)
			}
		})
	}

	// The remote sh -c gives back the exact arguments.
	args := []string{"a b", "it's", `$HOME`, "`id`", "", `\n"x"`, "*", "--"}
	argv := sshArgv("cfg", "env", append([]string{"--", "printf", `%s\n`}, args...))

	out, err := exec.CommandContext(t.Context(), "/bin/sh", "-c", argv[len(argv)-1]).Output()
	if err != nil {
		t.Fatal(err)
	}

	if got := strings.Split(strings.TrimSuffix(string(out), "\n"), "\n"); !slices.Equal(got, args) {
		t.Errorf("sh -c gives %q; want %q", got, args)
	}
}

// -h after "--" goes to the remote command: it does not show the help.
func TestSSHHelpAfterDashes(t *testing.T) {
	code, out, errOut := runIn(t, "ssh", "nosuch", "--", "git", "--help")
	if code != 2 || strings.Contains(out, "Usage:") || !strings.Contains(errOut, "no sandbox named 'nosuch'") {
		t.Errorf("exit code %d, stdout %q, stderr %q", code, out, errOut)
	}
}

func TestForwards(t *testing.T) {
	got, _, err := forwards([]string{"5173", "8080:80"})
	want := []string{
		"-N", "-o", "ExitOnForwardFailure=yes",
		"-L", "localhost:5173:localhost:5173", "-L", "localhost:8080:localhost:80",
	}

	if err != nil || !slices.Equal(got, want) {
		t.Errorf("forwards = %q, %v; want %q", got, err, want)
	}

	for _, bad := range [][]string{nil, {"0"}, {"70000"}, {"80:"}, {":80"}, {"1:2:3"}, {"web"}} {
		if _, _, err := forwards(bad); err == nil {
			t.Errorf("forwards(%q): no error", bad)
		}
	}
}
