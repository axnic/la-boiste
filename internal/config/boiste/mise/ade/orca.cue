// Package ade holds the ADEs of the Host that drive agents in the sandbox over
// SSH, one file for each. An ADE is used like a preset: it mounts volumes for
// the data that must survive a rebuild, and opens the hosts that the sandbox is
// known to need. Only Orca was run with a sandbox.
//
// The five are ADEs that document a remote machine over SSH: Orca, Cursor,
// Devin Desktop (the new name of Windsurf), the Codex app and Warp. Not here:
// an ADE with no SSH (Conductor). "Most used" has no common measure: this is a
// choice, not a ranking.
package ade

import "la-boiste.dev/boiste/mise/preset"

// Orca (the IDE of the Host) works in the sandbox over SSH: the Host deploys a
// server (orcad) in the sandbox, and the workspaces live there. The three
// volumes keep what must survive a rebuild. The hosts are not opened: the Host
// uploads the server, the sandbox downloads nothing for it.
//
// Use: (ade.orca & {#workspaces: volumes.orca, #data: volumes.orcadata, #runtime: volumes.orcaruntime}).#use
orca: preset.#Preset & {
	// Worktrees of the workspaces.
	#workspaces: _
	// The data of the server (SQLite): a disk, so a real filesystem.
	#data: {kind: "disk", ...}
	// The deployed server. A disk with ext4: Orca treats virtiofs as remote and
	// refuses to restart on it.
	#runtime: {kind: "disk", ...}

	// Orca lists the processes with "ps -axo ...,tpgid=" to see that an agent
	// runs in the foreground. The "ps" of BusyBox refuses these options.
	#packages: {procps: true}

	// The result to unify into "sandbox".
	#use: mounts: {
		"/home/agent/orca":         #workspaces
		"/home/agent/.orca":        #data
		"/home/agent/.orca-remote": #runtime
		...
	}
}
