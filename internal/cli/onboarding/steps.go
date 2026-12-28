package onboarding

import (
	"fmt"
	"slices"
	"strings"

	"la-boiste/internal/config/scaffold"
)

// allSteps are the questions, in their order. The answers add the ones about each
// MCP server. The optional ones are never asked: the agent adds one when the
// user wants a product of these packages.
func allSteps(o *setup) []step {
	steps := []step{
		agentStep, networkStep, langStep,
		installStep(o), buildHostsStep, hostsStep(o),
		gitProviderStep, accessStep(o), authorStep,
		extraStep("preset"), extraStep("ade"), extraStep("ide"),
		mcpStep,
	}
	for i, s := range o.Servers {
		steps = append(steps, serverSteps(i, s)...)
	}

	return append(steps, sizeStep, folderStep, writeStep)
}

// extraStep is the answer that takes the products of a package of the library.
func extraStep(pkg string) step {
	return step{key: pkg, optional: true, set: func(o *setup, v string) error { return setExtras(o, pkg, v) }}
}

// setExtras keeps the presets, the ADEs or the IDEs: only of the library.
func setExtras(o *setup, pkg, v string) error {
	o.Extras = slices.DeleteFunc(o.Extras, func(p scaffold.Product) bool { return p.Package == pkg })

	if v == noAnswer {
		return nil
	}

	for _, name := range values(v) {
		p, found, err := scaffold.FindProduct(pkg, name)

		switch {
		case err != nil:
			return err
		case !found:
			c, err := scaffold.Category(pkg)
			if err != nil {
				return err
			}

			return fmt.Errorf("use %s, or none", strings.Join(c.Names(), ", "))
		}

		o.Extras = scaffold.AddProduct(o.Extras, p)
	}

	return nil
}

func oneOf(v string, allowed ...string) error {
	if !slices.Contains(allowed, v) {
		last := len(allowed) - 1

		return fmt.Errorf("use %s or %s", strings.Join(allowed[:last], ", "), allowed[last])
	}

	return nil
}

// values are the values of an answer, which has commas between them.
func values(v string) []string {
	list := strings.Split(v, ",")
	for i, s := range list {
		list[i] = strings.TrimSpace(s)
	}

	return list
}

// appendOnce appends v to the list, one time.
func appendOnce(list []string, v string) []string {
	if slices.Contains(list, v) {
		return list
	}

	return append(list, v)
}
