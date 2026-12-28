package onboarding

import (
	"slices"
	"strings"

	"la-boiste/internal/config/scaffold"
)

var agentStep = onboardStep{
	key: "agent", many: true, ask: "Which AI agents do you want in the sandbox?",
	options: []string{"claude: Claude Code", "codex: Codex CLI", "gemini: Gemini CLI", "copilot: GitHub Copilot CLI", "qwen: Qwen Code", "opencode: OpenCode"},
	hint:    "any other agent: its name. A name of the library is used as it is, for example devin. For another one, for example plandex, the next steps find how to install it",
	library: []string{"agentic", "ade"}, // an ADE is the editor of an agent: it has no question, the agent adds it with ade=
	set:     setAgents,
}

// setAgents keeps the agents of the library, and the names of the others.
func setAgents(o *onboarding, v string) error {
	o.Agents, o.otherAgents = nil, nil

	for a := range strings.SplitSeq(v, ",") {
		a = strings.TrimSpace(a)

		p, found, err := scaffold.FindProduct("agentic", a)

		switch {
		case err != nil:
			return err
		case found:
			o.Agents = scaffold.AddProduct(o.Agents, p)
		default:
			if err := checkOther(a); err != nil {
				return err
			}

			if !slices.Contains(o.otherAgents, a) {
				o.otherAgents = append(o.otherAgents, a)
			}
		}
	}

	return nil
}
