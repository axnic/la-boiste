package onboarding

import (
	"fmt"

	"la-boiste/internal/config/scaffold"
)

var langStep = step{
	key: "lang", many: true, ask: "Which programming languages do your projects use?",
	options: []string{"none: no language, the agent only", "node: Node.js and npm", "python.uv: Python and uv", "go: Go", "rust: Rust and cargo", "java.maven: Java and Maven", "java.gradle: Java and Gradle"},
	hint:    "any other language: its name. la-boiste uses a name of the library as it is, for example elixir. For another name, for example gleam, the next steps find how to install it",
	library: []string{"lang", "preset", "ide"}, // a preset and an IDE come with the languages: no question, the agent adds them with preset= and ide=
	set:     setLanguages,
}

// setLanguages keeps the languages of the library, and the names of the others.
func setLanguages(o *setup, v string) error {
	o.Languages, o.others = nil, nil

	if v == noAnswer {
		return nil
	}

	for _, l := range values(v) {
		p, found, err := scaffold.FindProduct("lang", l)

		switch {
		case err != nil:
			return err
		case found:
			o.Languages = scaffold.AddProduct(o.Languages, p)
		case checkOther(l) != nil:
			return fmt.Errorf("use a name of the library, none alone, or the name of another language in lower case")
		default:
			o.others = appendOnce(o.others, l)
		}
	}

	return nil
}
