package store

import (
	"io"
	"os"
)

// Env is what the CLI reads from the world: variables, hostname and the streams. Tests fake it.
type Env struct {
	Getenv   func(string) string
	Hostname func() (string, error)
	Stdin    io.Reader
	Stdout   io.Writer
	Stderr   io.Writer
}

// OSEnv is the real environment of the process.
func OSEnv() Env {
	return Env{Getenv: os.Getenv, Hostname: os.Hostname, Stdin: os.Stdin, Stdout: os.Stdout, Stderr: os.Stderr}
}
