package ade

// Orca (the IDE of the Host) works in the sandbox over SSH: the Host deploys a
// server (orcad) in the sandbox, and the workspaces live there. The three
// volumes keep what must survive a rebuild. The hosts are not opened: the Host
// uploads the server, the sandbox downloads nothing for it.
//
// Use: (ade.orca & {#workspaces: volumes.orca, #data: volumes.orcadata, #runtime: volumes.orcaruntime}).#use
orca: {
	// Worktrees of the workspaces.
	#workspaces: _
	// The data of the server (SQLite): a disk, so a real filesystem.
	#data: {kind: "disk", ...}
	// The deployed server. A disk with ext4: Orca treats virtiofs as remote and
	// refuses to restart on it.
	#runtime: {kind: "disk", ...}

	// The result to unify into "sandbox".
	#use: {
		mounts: {
			"/home/agent/orca":         #workspaces
			"/home/agent/.orca":        #data
			"/home/agent/.orca-remote": #runtime
			...
		}
		...
	}
}
