package onboarding

import (
	"fmt"
	"slices"
	"strings"

	"la-boiste/internal/config/scaffold"
)

var langStep = onboardStep{
	key: "lang", many: true, ask: "Which programming languages do your projects use?",
	options: []string{"none: no language, the agent only", "node: Node.js and npm", "python.uv: Python and uv", "go: Go", "rust: Rust and cargo", "java.maven: Java and Maven", "java.gradle: Java and Gradle"},
	hint:    "any other language: its name. A name of the library is used as it is, for example elixir. For another one, for example gleam, the next steps find how to install it",
	library: []string{"lang", "preset", "ide"}, // a preset and an IDE come with the languages: no question, the agent adds them with preset= and ide=
	set:     setLanguages,
}

// setLanguages keeps the languages of the library, and the names of the others.
func setLanguages(o *onboarding, v string) error {
	o.Languages, o.others = nil, nil

	if v == noAnswer {
		return nil
	}

	for l := range strings.SplitSeq(v, ",") {
		l = strings.TrimSpace(l)

		p, found, err := scaffold.FindProduct("lang", l)

		switch {
		case err != nil:
			return err
		case found:
			o.Languages = scaffold.AddProduct(o.Languages, p)
		case !languageName.MatchString(l):
			return fmt.Errorf("use a name of the library, none, or the name of another language in lower case")
		case !slices.Contains(o.others, l):
			o.others = append(o.others, l)
		}
	}

	return nil
}
