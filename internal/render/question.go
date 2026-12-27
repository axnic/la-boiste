package render

import (
	"bufio"
	"fmt"
	"io"
	"slices"
	"strings"
)

// The choices of a question that a user confirms.
const (
	Yes = "yes"
	No  = "no"
)

// Question is a question to the user in a terminal. The text that shows the
// choices and the reading of the answer come from the same values: the choice in
// capitals is always the one that Enter gives.
type Question struct {
	text    string
	choices []string
	def     string
}

// NewQuestion makes a question. The user answers with the first letter of a
// choice, so two choices cannot start with the same one. It panics when they do,
// or when def is not a choice.
func NewQuestion(text string, choices []string, def string) Question {
	keys := map[byte]bool{}
	for _, c := range choices {
		keys[c[0]] = true
	}

	if len(keys) != len(choices) || !slices.Contains(choices, def) {
		panic(fmt.Sprintf("question %q: choices %q, default %q", text, choices, def))
	}

	return Question{text, choices, def}
}

// Confirmation is a question whose answer is no, unless the user says yes.
func Confirmation(text string) Question { return NewQuestion(text, []string{Yes, No}, No) }

// Approve asks for one command: the box of CommandGrouped shows it.
var Approve = Confirmation("Approve?")

// String is the question with its choices: "Remove a? [y/N]". A choice other
// than yes and no shows its words: "[y/n/(S)kip build]".
func (q Question) String() string {
	shown := make([]string, 0, len(q.choices))

	for _, c := range q.choices {
		key := c[:1]
		if c == q.def {
			key = strings.ToUpper(key)
		}

		if c != Yes && c != No {
			key = "(" + key + ")" + c[1:]
		}

		shown = append(shown, key)
	}

	return q.text + " [" + strings.Join(shown, "/") + "]"
}

// Ask shows the question on w and reads the answer on in (see Read).
func (q Question) Ask(in *bufio.Reader, w io.Writer) string {
	_, _ = fmt.Fprint(w, q.String()+" ") // a lost question gets no answer

	return q.Read(in, w)
}

// Read reads the answer to the question that is on w. On a terminal, the
// selector takes the place of the prompt (see selectOn). Else it reads a line: a
// choice, by its first letter, its first word or all its words, in any case.
// Enter gives the default. After another answer, it asks again on w. The end of
// the input gives "", which is no choice.
func (q Question) Read(in *bufio.Reader, w io.Writer) string {
	if answer, ok := q.selectOn(in, w); ok {
		return answer
	}

	for {
		line, err := in.ReadString('\n')
		if err != nil && line == "" {
			return ""
		}

		got := strings.ToLower(strings.TrimSpace(line))
		if got == "" {
			return q.def
		}

		for _, c := range q.choices {
			word, _, _ := strings.Cut(c, " ")
			if got == c[:1] || got == word || got == c {
				return c
			}
		}

		_, _ = fmt.Fprintf(w, "Type %s. %s ", q.keys(), q)
	}
}

// keys lists the letters that answer the question: "y or n", "y, n or s".
func (q Question) keys() string {
	keys := make([]string, 0, len(q.choices))
	for _, c := range q.choices {
		keys = append(keys, c[:1])
	}

	last := len(keys) - 1

	return strings.Join(keys[:last], ", ") + " or " + keys[last]
}
