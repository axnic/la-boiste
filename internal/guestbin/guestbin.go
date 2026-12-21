// Package guestbin holds the lbguest program (linux/arm64) that the daemon
// installs in the MicroVM. `mise run build` compiles it into lbguest.bin.
package guestbin

import _ "embed"

//go:embed lbguest.bin
var Binary []byte
