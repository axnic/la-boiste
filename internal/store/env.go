package store

import (
	"io"
	"os"

	"golang.org/x/text/message"
)

// Env is what the CLI reads from the world: variables, hostname and the streams. Tests fake it. P formats the messages
// in the language of the environment (see i18n.Printer): the command lines set it before they build their commands.
type Env struct {
	Getenv   func(string) string
	Hostname func() (string, error)
	Stdin    io.Reader
	Stdout   io.Writer
	Stderr   io.Writer
	P        *message.Printer
}

// OSEnv is the real environment of the process.
func OSEnv() Env {
	return Env{Getenv: os.Getenv, Hostname: os.Hostname, Stdin: os.Stdin, Stdout: os.Stdout, Stderr: os.Stderr}
}
