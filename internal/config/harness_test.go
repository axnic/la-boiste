package config

import (
	"maps"
	"os"
	"path/filepath"
	"testing"
)

// TestHarnessHelpers embeds the output of every harness helper in one sandbox:
// each helper is a function with its own "#volume", so they do not conflict.
func TestHarnessHelpers(t *testing.T) {
	const src = `package lb

import (
	"list"
	"la-boiste.dev/boiste"
)

name: "agents"
volumes: {
	claude: kind: "dir"
	codex: kind: "dir"
	gemini: kind: "dir"
	copilot: kind: "dir"
	qwen: kind: "dir"
	auggie: kind: "dir"
	oc: kind: "dir"
	occ: kind: "dir"
	goose: kind: "dir"
	goosec: kind: "dir"
}
sandbox: {
	(boiste.#ClaudeCode & {#volume: volumes.claude}).out
	(boiste.#Codex & {#volume: volumes.codex}).out
	(boiste.#GeminiCLI & {#volume: volumes.gemini}).out
	(boiste.#CopilotCLI & {#volume: volumes.copilot}).out
	(boiste.#QwenCode & {#volume: volumes.qwen}).out
	(boiste.#Auggie & {#volume: volumes.auggie}).out
	(boiste.#OpenCode & {#volume: volumes.oc, #configVolume: volumes.occ}).out
	(boiste.#Goose & {#volume: volumes.goose, #configVolume: volumes.goosec}).out
	image: from: "img:1"
	allowOutbound: list.Concat([boiste.outbounds.OpenAI, boiste.outbounds.Google, boiste.outbounds.GitHubCopilot,
		boiste.outbounds.Qwen, boiste.outbounds.OpenCode, boiste.outbounds.Anthropic])
}
`

	dir := t.TempDir()

	p := filepath.Join(dir, "Boistefile.cue")
	if err := os.WriteFile(p, []byte(src), 0o600); err != nil {
		t.Fatal(err)
	}

	v, err := Load(p)
	if err != nil {
		t.Fatal(err)
	}

	s, _, err := Decode(v, dir)
	if err != nil {
		t.Fatal(err)
	}

	wantEnv := map[string]string{
		"CLAUDE_CONFIG_DIR": "/home/agent/.claude",
		"CODEX_HOME":        "/home/agent/.codex",
		"COPILOT_HOME":      "/home/agent/.copilot",
	}

	env := map[string]string{}
	for k, val := range s.Sandbox.Env {
		env[k] = val.Literal
	}

	if !maps.Equal(env, wantEnv) {
		t.Errorf("env %v, want %v", env, wantEnv)
	}

	wantMounts := map[string]string{
		"/home/agent/.claude":               "claude",
		"/home/agent/.codex":                "codex",
		"/home/agent/.gemini":               "gemini",
		"/home/agent/.copilot":              "copilot",
		"/home/agent/.qwen":                 "qwen",
		"/home/agent/.augment":              "auggie",
		"/home/agent/.local/share/opencode": "oc",
		"/home/agent/.config/opencode":      "occ",
		"/home/agent/.local/share/goose":    "goose",
		"/home/agent/.config/goose":         "goosec",
	}

	mounts := map[string]string{}
	for k, m := range s.Sandbox.Mounts {
		mounts[k] = m.Name
	}

	if !maps.Equal(mounts, wantMounts) {
		t.Errorf("mounts %v, want %v", mounts, wantMounts)
	}
}
