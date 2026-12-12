package cli

import (
	"bytes"

	"golang.org/x/text/message"

	"github.com/axnic/boiste/internal/i18n"
	"github.com/axnic/boiste/internal/store"
)

// testP is the printer of the tests: the default language, French.
func testP() *message.Printer {
	return i18n.Printer(func(string) string { return "" })
}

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
