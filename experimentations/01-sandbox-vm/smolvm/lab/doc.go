// Package lab holds the helpers shared by the smol experimentations: create,
// start, stop and delete micro-VMs with the smolvm Go SDK, run commands in the
// guest, read the guest memory, and clean up by name prefix.
//
// The SDK talks to a local smolvm server, which the program never starts: see
// [Client]. The msb/lab package exposes the same names and signatures on top
// of the microsandbox SDK, so that an experimentation reads the same for both
// tools. The differences (Options fields that this tool cannot honour,
// ErrUnsupported, "SDK gap" comments) are results of the comparison.
//
// Every micro-VM and volume name must start with [Prefix]; experimentations
// use "lb-t<ID>-<what>" and clear them with [CleanupPrefix] in Teardown.
package lab
