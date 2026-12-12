package motd

import (
	"golang.org/x/text/message"

	"github.com/axnic/boiste/internal/i18n"
	"strings"
	"testing"

	"github.com/axnic/boiste/internal/agent"
	"github.com/axnic/boiste/internal/rpc"
)

// Each check is a line, with its name and its detail; the facts follow after a gap.
func TestRenderShowsChecksAndFacts(t *testing.T) {
	out := Render(Input{P: frP(),
		User: "agent", Host: "boiste",
		Checks: []*rpc.Check{
			{Name: "vMCP", Verdict: rpc.Verdict_VERDICT_OK, Detail: "répond, 3 outil(s)"},
			{Name: "registre", Verdict: rpc.Verdict_VERDICT_KO, Detail: "injoignable"},
		},
		Facts: agent.Facts{Load: "0.10 0.20 0.30"},
	})

	for _, want := range []string{"Bienvenue dans", "agent@boiste", "vMCP", "répond, 3 outil(s)", "registre", "injoignable", "Charge", "0.10 0.20 0.30"} {
		if !strings.Contains(out, want) {
			t.Errorf("missing %q in:\n%s", want, out)
		}
	}
}

// A check that never set its verdict is a KO, not an OK.
func TestUnsetVerdictReadsKO(t *testing.T) {
	if s := state(rpc.Verdict_VERDICT_UNSPECIFIED); s == 0 {
		t.Fatal("an unset verdict reads as OK")
	}
}

func TestHuman(t *testing.T) {
	cases := map[int64]string{512: "512.0K", 1536: "1.5M", 1572864: "1.5G"}
	for kib, want := range cases {
		if got := human(kib); got != want {
			t.Errorf("human(%d) = %q, want %q", kib, got, want)
		}
	}
}

// frP is the printer of the tests: the default language, French.
func frP() *message.Printer {
	return i18n.Printer(func(string) string { return "" })
}
