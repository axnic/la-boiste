package cli

import (
	"bytes"
	"maps"

	"github.com/axnic/la-boiste/internal/store"
)

// fakeEnv returns an Env with the given variables and hostname, and the buffers its stdout and stderr write to.
func fakeEnv(vars map[string]string, host string) (store.Env, *bytes.Buffer, *bytes.Buffer) {
	var out, errOut bytes.Buffer

	// The tests are written in French: a fake user without a language of its own speaks French.
	if !hasLang(vars) {
		vars = withLang(vars)
	}

	return store.Env{
		Getenv:   func(k string) string { return vars[k] },
		Hostname: func() (string, error) { return host, nil },
		Stdout:   &out,
		Stderr:   &errOut,
	}, &out, &errOut
}

// hasLang reports whether vars names a language, in the order the commands read them.
func hasLang(vars map[string]string) bool {
	for _, k := range []string{"BOISTE_LANG", "LC_ALL", "LANG"} {
		if _, ok := vars[k]; ok {
			return true
		}
	}

	return false
}

// withLang returns a copy of vars with BOISTE_LANG=fr.
func withLang(vars map[string]string) map[string]string {
	out := map[string]string{"BOISTE_LANG": "fr"}
	maps.Copy(out, vars)

	return out
}
