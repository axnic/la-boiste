// Package experiment runs experimentation protocols.
//
// One experimentation is one struct in one file. It embeds Info (identity and
// ordered dependencies), has a Run method (the body), and registers itself
// in a package-level variable:
//
//	type EchoHello struct{ experiment.Info }
//
//	var _ = experiment.Register(&EchoHello{experiment.Info{ID: "T1", Name: "echo-hello", Domain: "demo"}})
//
//	func (x *EchoHello) Run(e *experiment.E) { ... }
//
// The program then calls Main. Optional Setup and Teardown methods (see
// Setuper and Teardowner) are found by type assertion. A run writes a log, a
// JSON file per experimentation, run.txt and a summary in the results
// directory.
package experiment

import (
	"cmp"
	"fmt"
	"regexp"
	"slices"
	"strconv"
	"strings"
)

// Info is the identity of an experimentation. Embed it in the struct and
// fill it in the Register call.
type Info struct {
	ID          string   // unique; letters, digits and "-" only, for example "T3"
	Name        string   // kebab-case, for example "memory-restitution"
	Domain      string   // for example "memory"; selected with --domain
	Description string   // shown in --list and in the JSON result
	DependsOn   []string // IDs of experimentations that must be PASS, in run order
}

// identity makes every struct that embeds Info satisfy Experimentation. The
// method is unexported, so only an embedded Info can provide it.
func (i Info) identity() Info { return i }

// Experimentation is one protocol: a struct that embeds Info and has a Run
// method.
type Experimentation interface {
	identity() Info
	// Run is the body. It declares steps with e.Step, e.Partial and e.Skip.
	Run(e *E)
}

// Setuper is an optional interface. Setup prepares the experimentation; an
// error skips Run and marks the experimentation FAIL. A typo in the method
// name is silently ignored: assert it with var _ experiment.Setuper = (*X)(nil).
type Setuper interface{ Setup(e *E) error }

// Teardowner is an optional interface. Teardown always runs, even after a
// Setup error or a panic.
type Teardowner interface{ Teardown(e *E) }

// Config is the value passed to Main.
type Config struct {
	// Name of the program, for example "02-network".
	Name string
	// Requires lists paths (relative to the working directory) of other
	// experiments programs; each one must have a results/ directory without FAIL.
	Requires []string
}

var (
	idPattern   = regexp.MustCompile(`^[A-Za-z0-9-]+$`)
	namePattern = regexp.MustCompile(`^[a-z0-9]+(-[a-z0-9]+)*$`)

	// registry holds the registered experimentations. It is filled while the
	// package variables are initialized, in one goroutine, before main starts.
	registry []Experimentation
)

// Register adds an experimentation to the program and returns it. Use it in
// a package-level variable declaration, one per file:
//
//	var _ = experiment.Register(&EchoHello{experiment.Info{...}})
//
// It panics on an invalid Info or a duplicate ID: both are programming errors
// that must stop the program at startup, and the panic message tells which.
func Register[T Experimentation](x T) T {
	if err := validate(x.identity()); err != nil {
		panic("experiment.Register: " + err.Error())
	}
	for _, y := range registry {
		if y.identity().ID == x.identity().ID {
			panic("experiment.Register: duplicate experimentation ID " + x.identity().ID)
		}
	}
	registry = append(registry, x)
	return x
}

func validate(i Info) error {
	switch {
	case !idPattern.MatchString(i.ID):
		return fmt.Errorf("invalid experimentation ID %q (Info.ID)", i.ID)
	case !namePattern.MatchString(i.Name):
		return fmt.Errorf("experimentation %s: Info.Name %q is not kebab-case", i.ID, i.Name)
	case i.Domain == "":
		return fmt.Errorf("experimentation %s: Info.Domain is empty", i.ID)
	}
	return nil
}

// naturalOrder compares IDs by letters, then by number: T2 before T10.
func naturalOrder(a, b string) int {
	split := func(id string) (string, int) {
		prefix := strings.TrimRight(id, "0123456789")
		n, _ := strconv.Atoi(id[len(prefix):]) // no digits: 0
		return prefix, n
	}
	pa, na := split(a)
	pb, nb := split(b)
	return cmp.Or(cmp.Compare(pa, pb), cmp.Compare(na, nb), cmp.Compare(a, b))
}

// sorted returns the experimentations in run order. The order does not depend
// on registration order: IDs in natural order, then each experimentation after
// its dependencies, which are visited in the order listed.
func sorted(xs []Experimentation) ([]Experimentation, error) {
	byID := map[string]Experimentation{}
	for _, x := range xs {
		byID[x.identity().ID] = x
	}
	ordered := slices.SortedFunc(slices.Values(xs), func(a, b Experimentation) int {
		return naturalOrder(a.identity().ID, b.identity().ID)
	})
	var out []Experimentation
	state := map[string]int{} // 1 = visiting, 2 = done
	var visit func(id string, path []string) error
	visit = func(id string, path []string) error {
		switch state[id] {
		case 2:
			return nil
		case 1:
			return fmt.Errorf("dependency cycle: %v -> %s", path, id)
		}
		state[id] = 1
		for _, d := range byID[id].identity().DependsOn {
			if _, ok := byID[d]; !ok {
				return fmt.Errorf("experimentation %s depends on unknown experimentation %s", id, d)
			}
			if err := visit(d, append(path, id)); err != nil {
				return err
			}
		}
		state[id] = 2
		out = append(out, byID[id])
		return nil
	}
	for _, x := range ordered {
		if err := visit(x.identity().ID, nil); err != nil {
			return nil, err
		}
	}
	return out, nil
}
