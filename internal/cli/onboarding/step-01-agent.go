package onboarding

import (
	"la-boiste/internal/config/scaffold"
)

var agentStep = step{
	key: "agent", many: true, ask: "Which AI agents do you want in the sandbox?",
	options: []string{"claude: Claude Code", "codex: Codex CLI", "gemini: Gemini CLI", "copilot: GitHub Copilot CLI", "qwen: Qwen Code", "opencode: OpenCode"},
	hint:    "any other agent: its name. la-boiste uses a name of the library as it is, for example devin. For another name, for example plandex, the next steps find how to install it",
	library: []string{"agentic", "ade"}, // an ADE is the editor of an agent: it has no question, the agent adds it with ade=
	set:     setAgents,
}

// setAgents keeps the agents of the library, and the names of the others.
func setAgents(o *setup, v string) error {
	o.Agents, o.otherAgents = nil, nil

	for _, a := range values(v) {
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

			o.otherAgents = appendOnce(o.otherAgents, a)
		}
	}

	return nil
}
