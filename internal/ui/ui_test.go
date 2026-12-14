package ui

import (
	"bytes"
	"errors"
	"strings"
	"testing"
	"time"
)

// newBuf returns a UI that writes to a buffer, not a terminal.
func newBuf() (*UI, *bytes.Buffer) {
	var buf bytes.Buffer
	return New(&buf), &buf
}

// rule is the rule that joins the rail under the header: 22 dashes between ┌ and ┘.
var rule = "┌" + strings.Repeat("─", 21) + "┘"

func TestHeaderMatchesSpec(t *testing.T) {
	u, buf := newBuf()
	u.Header("Bienvenue dans", "l'agent-sandbox la-boiste")

	want := "   ⣇⡀ ⢀⡀ ⠄ ⢀⣀ ⣰⡀ ⢀⡀   │ Bienvenue dans\n" +
		"   ⠧⠜ ⠣⠜ ⠇ ⠭⠕ ⠘⠤ ⠣⠭   │ l'agent-sandbox la-boiste\n" +
		rule + "\n" +
		"│\n"
	if buf.String() != want {
		t.Errorf("got\n%s\nwant\n%s", buf.String(), want)
	}
}

func TestRailIsInColumn22(t *testing.T) {
	u, buf := newBuf()
	u.Header("Diagnostic de", "l'agent-sandbox")

	for _, line := range strings.Split(strings.TrimSuffix(buf.String(), "\n"), "\n")[:2] {
		if r := []rune(line); r[22] != '│' {
			t.Errorf("column 22 of %q is %q, want the rail", line, r[22])
		}
	}
}

func TestTableRowAlignment(t *testing.T) {
	u, buf := newBuf()
	u.Line(Line{State: OK, Label: "Passerelle", Text: "actif depuis 2 h 05"})
	u.Line(Line{State: Info, Label: "Utilisateur", Text: "agent@boiste"})

	want := "✓  Passerelle      actif depuis 2 h 05\n" +
		"●  Utilisateur     agent@boiste\n"
	if buf.String() != want {
		t.Errorf("got\n%s\nwant\n%s", buf.String(), want)
	}
}

func TestLongLabelKeepsValueOnSameLine(t *testing.T) {
	u, buf := newBuf()
	u.Line(Line{State: Warn, Label: "tokens des registres non rafraîchis", Text: "gcloud introuvable"})

	want := "▲  tokens des registres non rafraîchis  gcloud introuvable\n"
	if buf.String() != want {
		t.Errorf("got\n%s\nwant\n%s", buf.String(), want)
	}
}

func TestContinuationAndHintUnderValue(t *testing.T) {
	u, buf := newBuf()
	u.Line(Line{State: KO, Label: "MCP", Text: "✓ gitlab  ✓ k8s", More: []string{"✗ grafana-prodbase (timeout)"}})
	u.Line(Line{State: Warn, Label: "gcloud", Text: "introuvable (optionnel)", Hint: "à installer"})

	want := "✗  MCP             ✓ gitlab  ✓ k8s\n" +
		"│                  ✗ grafana-prodbase (timeout)\n" +
		"▲  gcloud          introuvable (optionnel)\n" +
		"│                  » à installer\n"
	if buf.String() != want {
		t.Errorf("got\n%s\nwant\n%s", buf.String(), want)
	}
}

func TestFreeLineWithSubLines(t *testing.T) {
	u, buf := newBuf()
	u.Line(Line{State: KO, Text: "Construction de l'agent-sandbox : échouée (docker, code 1)", Detail: "E: Unable to locate package foo"})
	u.Line(Line{State: Warn, Text: "Supervisor arrêté", Hint: "lire supervisor.log"})

	want := "✗  Construction de l'agent-sandbox : échouée (docker, code 1)\n" +
		"│    E: Unable to locate package foo\n" +
		"▲  Supervisor arrêté\n" +
		"│    » lire supervisor.log\n"
	if buf.String() != want {
		t.Errorf("got\n%s\nwant\n%s", buf.String(), want)
	}
}

func TestDetailKeepsTheLastTenLines(t *testing.T) {
	var lines []string
	for i := 'a'; i < 'a'+15; i++ {
		lines = append(lines, "ligne "+string(i))
	}

	u, buf := newBuf()
	u.Line(Line{State: KO, Text: "échec", Detail: strings.Join(lines, "\n")})

	got := strings.Split(strings.TrimSuffix(buf.String(), "\n"), "\n")
	if len(got) != 11 {
		t.Fatalf("got %d lines, want the line and 10 sub-lines: %q", len(got), buf.String())
	}

	if got[1] != "│    ligne f" || got[10] != "│    ligne o" {
		t.Errorf("sub-lines = %q … %q, want the last ten", got[1], got[10])
	}
}

func TestSummaries(t *testing.T) {
	u, buf := newBuf()
	u.Done("Tout est bon.")
	u.Fail("up a échoué : voir ci-dessus.")
	u.Close()

	want := "└─ Tout est bon.\n└─ ✗ up a échoué : voir ci-dessus.\n└\n"
	if buf.String() != want {
		t.Errorf("got %q, want %q", buf.String(), want)
	}
}

func TestDuration(t *testing.T) {
	for d, want := range map[time.Duration]string{
		18 * time.Second:  "18 s",
		65 * time.Second:  "1 min 05",
		102 * time.Second: "1 min 42",
		30 * time.Minute:  "30 min",
		2*time.Hour + 5*time.Minute + 4*time.Second: "2 h 05",
	} {
		if got := Duration(d); got != want {
			t.Errorf("Duration(%v) = %q, want %q", d, got, want)
		}
	}
}

func TestSpinnerWithoutTerminalWritesOnlyTheEndLine(t *testing.T) {
	u, buf := newBuf()
	u.Spin("Construction du binaire (go build)").Stop(OK, "terminée", "")

	want := "✓  Construction du binaire (go build) : terminée\n"
	if buf.String() != want {
		t.Errorf("got %q, want %q", buf.String(), want)
	}
}

func TestSpinnerFailureShowsDetail(t *testing.T) {
	u, buf := newBuf()
	u.Spin("Reconstruction de l'image (compose build --pull)").Stop(KO, "échouée (docker, code 1)", "Step 6/9 : RUN …")

	want := "✗  Reconstruction de l'image (compose build --pull) : échouée (docker, code 1)\n│    Step 6/9 : RUN …\n"
	if buf.String() != want {
		t.Errorf("got %q, want %q", buf.String(), want)
	}
}

func TestSpinnerHintIsGreyUnderTheValue(t *testing.T) {
	const detail, hint = "la-boiste@127.0.0.1: Permission denied (publickey).", "la-boiste up"

	var plain, colored bytes.Buffer
	Plain(&plain, false).Spin("ssh la-boiste").StopHint(KO, "", detail, hint)
	Plain(&colored, true).Spin("ssh la-boiste").StopHint(KO, "", detail, hint)

	want := "✗  ssh la-boiste\n" +
		"│    " + detail + "\n" +
		"│" + strings.Repeat(" ", 18) + "» " + hint + "\n"
	if plain.String() != want {
		t.Errorf("plain = %q, want %q", plain.String(), want)
	}

	wantColored := "\x1b[31m✗\x1b[0m  ssh la-boiste\n" +
		"\x1b[2m│\x1b[0m    " + detail + "\n" +
		"\x1b[2m│\x1b[0m" + strings.Repeat(" ", 18) + "\x1b[2m» " + hint + "\x1b[0m\n"
	if colored.String() != wantColored {
		t.Errorf("colored = %q, want %q", colored.String(), wantColored)
	}
}

func TestSpinnerFrames(t *testing.T) {
	if got := strings.Join(frames[:], ""); got != "⠴⠦⠖⠲" {
		t.Errorf("frames = %s, want ⠴⠦⠖⠲", got)
	}
}

func TestNoColor(t *testing.T) {
	// On a terminal, NO_COLOR (non-empty) removes the colors; an empty NO_COLOR does not count.
	for _, tc := range []struct {
		env     string
		colored bool
	}{{"1", false}, {"", true}} {
		t.Setenv("NO_COLOR", tc.env)

		var buf bytes.Buffer

		u := newUI(&buf, true)
		u.Line(Line{State: OK, Label: "x", Text: "y"})

		if got := strings.ContainsRune(buf.String(), '\x1b'); got != tc.colored {
			t.Errorf("NO_COLOR=%q: ESC present %v, want %v", tc.env, got, tc.colored)
		}
	}
}

func TestPlainKeepsItsColorChoice(t *testing.T) {
	var buf bytes.Buffer
	Plain(&buf, true).Line(Line{State: Info, Label: "Charge", Text: "0.42"})

	if !strings.Contains(buf.String(), "\x1b[94m") {
		t.Errorf("Plain with color: no blue label in %q", buf.String())
	}
}

func TestExitCarriesItsCode(t *testing.T) {
	var (
		err error = ExitError{Code: 2}
		e   ExitError
	)
	if !errors.As(err, &e) || e.Code != 2 {
		t.Errorf("errors.As(ExitError{2}) = %+v", e)
	}
}

// A title is drawn gray, whole.
func TestTitleIsGray(t *testing.T) {
	var buf strings.Builder

	if got := Plain(&buf, true).title("l'agent-sandbox la-boiste"); got != "\x1b[90ml'agent-sandbox la-boiste\x1b[0m" {
		t.Errorf("title = %q", got)
	}
}

// A detail line is cropped to lineWidth columns, the rail included, with an ellipsis; SGR codes take no column.
func TestDetailIsCropped(t *testing.T) {
	var buf strings.Builder
	u := Plain(&buf, true)

	long := strings.Repeat("x", 200)
	u.detail(long)

	line := strings.TrimRight(buf.String(), "\n")
	if got := visible(line); got != lineWidth {
		t.Errorf("visible width = %d, want %d", got, lineWidth)
	}

	if !strings.HasSuffix(line, "…") {
		t.Errorf("no ellipsis at the crop: %q", line[len(line)-10:])
	}

	styled := "\x1b[90m[2026-12-11 21:28:17]\x1b[0m " + strings.Repeat("y", 200)
	if got := visible(fit("", styled, lineWidth)); got != lineWidth {
		t.Errorf("styled visible width = %d, want %d", got, lineWidth)
	}
}

// A main line is cropped like the sub-lines: the label and the value of a long line stay within lineWidth.
func TestMainLineIsCropped(t *testing.T) {
	var buf strings.Builder
	u := Plain(&buf, true)

	u.put(u.rail() + " " + strings.Repeat("y", 200))

	line := strings.TrimRight(buf.String(), "\n")
	if got := visible(line); got != lineWidth {
		t.Errorf("visible width = %d, want %d", got, lineWidth)
	}
}

func TestTableAlignsValuesInOneColumn(t *testing.T) {
	u, buf := newBuf()
	u.Table([]Line{
		{State: OK, Label: "supervisor", Text: "running for 9h11m52s, 1 session(s) open"},
		{State: OK, Label: "mcp elasticsearch-privbase", Text: "linked"},
		{State: KO, Label: "mcp grafana-privbase", Text: "vMCP: failing backend", Hint: "check the backend"},
		{State: KO, Label: "mcp kubernetes", Text: "vMCP: failing backend"},
		{State: OK, Label: "registry", Text: "zot registry:5000 reachable, authentication required"},
	})

	lines := strings.Split(strings.TrimRight(buf.String(), "\n"), "\n")
	if len(lines) != 6 {
		t.Fatalf("got %d lines:\n%s", len(lines), buf.String())
	}

	// The value column is the longest label (26) plus two spaces, after the glyph and its two spaces: 3+28.
	want := []string{"running", "linked", "vMCP", "", "vMCP", "zot"}
	for i, l := range lines {
		r := []rune(l)
		if i == 3 { // the Hint sub-line
			if got := string(r[31:]); !strings.HasPrefix(got, "» check") || strings.TrimSpace(string(r[:31])) != "│" {
				t.Errorf("hint not in value column: %q", l)
			}

			continue
		}

		if got := string(r[31:]); !strings.HasPrefix(got, want[i]) || r[30] != ' ' || r[29] != ' ' {
			t.Errorf("line %d: value not at column 31: %q", i, l)
		}
	}

	// The column does not leak out of Table.
	buf.Reset()
	u.Line(Line{State: OK, Label: "a", Text: "b"})

	if want := "✓  a" + strings.Repeat(" ", 15) + "b\n"; buf.String() != want {
		t.Errorf("got %q want %q", buf.String(), want)
	}
}
