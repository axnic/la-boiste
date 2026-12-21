// Package secrets maps the secrets of a machine (the sandbox or an MCP server)
// to msb options. The real value of a secret goes to msb only: the
// MicroVM gets a placeholder, and msb puts the value into the HTTP headers of
// the requests to the "sendTo" hosts (TLS interception reads the headers).
//
// Nothing here logs or returns a value: errors name the variable only.
package secrets

import (
	"fmt"
	"sort"

	ms "github.com/superradcompany/microsandbox/sdk/go"

	"la-boiste/internal/config"
)

// Entries reads the values on the Host and returns the msb secrets.
//
// The placeholder is "LB_PH_<NAME>": the default one holds a "$", and a client
// that encodes it as %24 breaks the substitution (experiment 05).
func Entries(m map[string]config.Secret, run config.Runner) ([]ms.SecretEntry, error) {
	names := make([]string, 0, len(m))
	for n := range m {
		names = append(names, n)
	}
	sort.Strings(names)
	var out []ms.SecretEntry
	for _, n := range names {
		s := m[n]
		v, err := s.From.Read(run)
		if err != nil {
			return nil, fmt.Errorf("secret %s: %w", n, err)
		}
		if v == "" {
			return nil, fmt.Errorf("secret %s: the source gives an empty value", n)
		}
		out = append(out, ms.Secret.Env(n, v, ms.SecretEnvOptions{Allow: s.SendTo, Placeholder: "LB_PH_" + n}))
	}
	return out, nil
}
