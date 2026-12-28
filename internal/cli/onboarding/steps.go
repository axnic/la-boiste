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
func allSteps(o *onboarding) []onboardStep {
	steps := []onboardStep{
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
func extraStep(pkg string) onboardStep {
	return onboardStep{key: pkg, optional: true, set: func(o *onboarding, v string) error { return setExtras(o, pkg, v) }}
}

// setExtras keeps the presets, the ADEs or the IDEs: only of the library.
func setExtras(o *onboarding, pkg, v string) error {
	o.Extras = slices.DeleteFunc(o.Extras, func(p scaffold.Product) bool { return p.Package == pkg })

	if v == noAnswer {
		return nil
	}

	for name := range strings.SplitSeq(v, ",") {
		p, found, err := scaffold.FindProduct(pkg, strings.TrimSpace(name))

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

func oneOf(to *string, v string, allowed []string) error {
	if !slices.Contains(allowed, v) {
		return fmt.Errorf("use %s", strings.Join(allowed, ", "))
	}

	*to = v

	return nil
}
