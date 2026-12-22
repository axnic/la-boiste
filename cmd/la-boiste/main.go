// Command la-boiste is the CLI of la boiste, and the host of its daemon. The
// package internal/cli holds the commands.
package main

import (
	"os"

	"la-boiste/internal/cli"
)

func main() { os.Exit(cli.Main(os.Args[1:], os.Stdin, os.Stdout, os.Stderr)) }
