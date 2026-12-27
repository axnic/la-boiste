package config

import (
	"strings"
	"testing"
)

// Each IDE and ADE mounts the volumes that the user gives.
func TestIDEAndADE(t *testing.T) {
	t.Parallel()

	for use, want := range map[string][]string{
		"ide.vscode & {#server: volumes.a}":                                            {"/home/agent/.vscode-server"},
		"ide.jetbrains & {#cache: volumes.a, #config: volumes.b, #plugins: volumes.c}": {"/home/agent/.cache/JetBrains", "/home/agent/.config/JetBrains", "/home/agent/.local/share/JetBrains"},
		"ide.zed & {#server: volumes.a, #data: volumes.b}":                             {"/home/agent/.zed_server", "/home/agent/.local/share/zed"},
		"ide.neovim & {#config: volumes.a, #data: volumes.b}":                          {"/home/agent/.config/nvim", "/home/agent/.local/share/nvim"},
		"ide.emacs & {#config: volumes.a}":                                             {"/home/agent/.emacs.d"},
		"ade.orca & {#workspaces: volumes.a, #data: volumes.b, #runtime: volumes.c}":   {"/home/agent/orca", "/home/agent/.orca", "/home/agent/.orca-remote"},
		"ade.cursor & {#server: volumes.a, #data: volumes.b}":                          {"/home/agent/.cursor-server", "/home/agent/.cursor"},
		"ade.devin & {#server: volumes.a, #data: volumes.b}":                           {"/home/agent/.windsurf-server", "/home/agent/.codeium"},
		"ade.codex & {#state: volumes.a}":                                              {"/home/agent/.codex"},
		"ade.warp & {#data: volumes.a}":                                                {"/home/agent/.warp"},
	} {
		pkg, _, _ := strings.Cut(use, ".")

		s, _, _ := decodeSrc(t, `package lb

import (
	"la-boiste.dev/boiste/mise"
	"la-boiste.dev/boiste/mise/`+pkg+`"
)

name: "tools"
volumes: {
	a: {kind: "disk", size: "1G"}
	b: {kind: "disk", size: "1G"}
	c: {kind: "disk", size: "1G"}
}
sandbox: mise.#Sandbox & (`+use+`).#use
`)

		for _, path := range want {
			if _, ok := s.Sandbox.Mounts[path]; !ok {
				t.Errorf("%s: no mount %s: %v", use, path, s.Sandbox.Mounts)
			}
		}
	}
}
