// Package diagnostic finds what is wrong in a configuration and on the Host,
// before anything starts. It returns typed checks; it does not know how to
// show them (the package render does). It runs no command in a MicroVM and
// uses no network.
package diagnostic

// Status is the result of one check.
type Status int

// Results of a check.
const (
	Skipped Status = iota // the check did not run: an earlier check failed
	Passed                // nothing is wrong
	Warning               // la-boiste can start, but something needs attention
	Failed                // la-boiste must not start
)

// Problem is one error in the configuration: the line that is wrong and why.
type Problem struct {
	// Path is the labels of the objects that hold the line, outermost first
	// ("sandbox", "mounts").
	Path []string
	// Leaf is the last element of the path of a schema error, so a number tells
	// that the line is an item of a list. It is "" for other problems.
	Leaf string
	// Line is the wrong line, as the configuration writes it.
	Line string
	// Message says why the line is wrong.
	Message string
	// HostPath is the absolute path on the Host that does not exist, or "".
	HostPath string
}

// Excerpt is the place of a syntax error in the configuration file.
type Excerpt struct {
	File      string // the base name of the file
	Line, Col int    // the place of the error
	Message   string // what is wrong
	// Lines is the source around the error, from line number First. It is
	// empty when the error has no known place: then only Message is known.
	First int
	Lines []string
}

// Check is the result of one check of the report.
type Check struct {
	Name     string
	Detail   string // a summary after the name
	Status   Status // the status before the problems and warnings: see Result
	Problems []Problem
	Warnings []string
	Excerpt  *Excerpt // set only for a syntax error
	// Tip tells how to correct a frequent cause of the problems, or is "".
	Tip string
	// Fix tells how to correct the Host (Doctor), or is "".
	Fix string
	// DeadRules counts the outbound rules that cannot work (strict: true).
	DeadRules int
}

// Result is the status that the check reports: a problem makes it fail, and a
// warning turns a pass into a warning.
func (c Check) Result() Status {
	switch {
	case len(c.Problems) > 0:
		return Failed
	case c.Status == Passed && len(c.Warnings) > 0:
		return Warning
	}

	return c.Status
}

// Report is the checks in the order that they are shown.
type Report struct {
	Checks []Check
}

// Counts is the number of checks for each result, and the number of errors.
type Counts struct {
	Passed, Failed, Warnings, Skipped int
	// Errors counts the problems of the failed checks; a failed check with no
	// problem counts as one error.
	Errors int
	// DeadRules counts the outbound rules that cannot work.
	DeadRules int
}

// Counts counts the checks by result.
func (r Report) Counts() Counts {
	var n Counts

	for _, c := range r.Checks {
		n.DeadRules += c.DeadRules

		switch c.Result() {
		case Passed:
			n.Passed++
		case Failed:
			n.Failed++
			n.Errors += max(1, len(c.Problems))
		case Warning:
			n.Warnings++
		case Skipped:
			n.Skipped++
		}
	}

	return n
}

// DocsRef is the Git ref of the docs that a message links: the release tag of
// the binary (cmd/la-boiste sets it), or main for a local build.
var DocsRef = "main"

// docURL is the address of a page of the docs ("security/known-limits.md#known-limits")
// for DocsRef: an installed binary has no docs folder.
func docURL(page string) string {
	return "https://github.com/axnic/la-boiste/blob/" + DocsRef + "/docs/" + page
}

// Failed reports whether a check failed: then nothing must start.
func (r Report) Failed() bool { return r.Counts().Failed > 0 }
