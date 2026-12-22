// Command la-boiste is the CLI of la boiste, and the host of its daemon. The
// package internal/cli holds the commands.
package main

import (
	"os"

	"la-boiste/internal/cli"
)

// version is the release tag. The release build sets it with
// -ldflags "-X main.version=<tag>". A local build keeps "dev".
var version = "dev"

func main() {
	cli.Version = version

	os.Exit(cli.Main(os.Args[1:], os.Stdin, os.Stdout, os.Stderr))
}
