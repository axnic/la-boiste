package cli

import (
	"bytes"

	"github.com/axnic/boiste/internal/store"
)

// fakeEnv returns an Env with the given variables and hostname, and the buffers its stdout and stderr write to.
func fakeEnv(vars map[string]string, host string) (store.Env, *bytes.Buffer, *bytes.Buffer) {
	var out, errOut bytes.Buffer

	return store.Env{
		Getenv:   func(k string) string { return vars[k] },
		Hostname: func() (string, error) { return host, nil },
		Stdout:   &out,
		Stderr:   &errOut,
		P:        testP(),
	}, &out, &errOut
}
