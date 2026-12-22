// Package lab holds the helpers shared by the msb experimentations: create,
// start, stop and delete micro-VMs with the microsandbox Go SDK, run commands
// in the guest, read the guest memory, and clean up by name prefix.
//
// The smol/lab package exposes the same names and signatures on top of the
// smolvm SDK, so that an experimentation reads the same for both tools. The
// differences between the two (Options fields that one tool cannot honour,
// ErrUnsupported, "SDK gap" comments) are results of the comparison.
//
// Every micro-VM and volume name must start with [Prefix]; experimentations
// use "lb-t<ID>-<what>" and clear them with [CleanupPrefix] in Teardown.
package lab
