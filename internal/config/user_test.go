package config

import (
	"strings"
	"testing"
)

// The user of the sandbox: the declared one, or "agent"; the login of an
// existing image is root with no declared user.
func TestUser(t *testing.T) {
	tests := []struct {
		name, sandbox string
		login         string
		account       User
		wantErr       string
	}{
		{name: "existing image", sandbox: `image: from: "node:22"`, login: "root", account: defaultUser},
		{name: "Dockerfile", sandbox: `image: from: dockerfile: inline: "FROM node:22"`, login: "agent", account: defaultUser},
		{
			name: "declared", sandbox: `image: from: "node:22", user: {name: "node", home: "/home/node"}`,
			login: "node", account: User{Name: "node", Home: "/home/node", UID: 1000, GID: 1000},
		},
		{
			name: "the group follows the uid", sandbox: `image: from: "x", user: {name: "dev", home: "/srv/dev", uid: 1234}`,
			login: "dev", account: User{Name: "dev", Home: "/srv/dev", UID: 1234, GID: 1234},
		},
		{name: "root", sandbox: `image: from: "x", user: {name: "root", home: "/root"}`, wantErr: "user.name"},
		{name: "shell characters", sandbox: `image: from: "x", user: {name: "a;b", home: "/home/a"}`, wantErr: "user.name"},
		{name: "home with a parent", sandbox: `image: from: "x", user: {name: "a", home: "/home/../etc"}`, wantErr: "user.home"},
		{name: "home of the system", sandbox: `image: from: "x", user: {name: "a", home: "/etc/a"}`, wantErr: "user.home"},
		{name: "uid 0", sandbox: `image: from: "x", user: {name: "a", home: "/home/a", uid: 0}`, wantErr: "user.uid"},
		{
			name: "mount on the home", wantErr: "the runtime writes to this path of the home",
			sandbox: `image: from: "x", user: {name: "a", home: "/home/a"}, mounts: "/home/a": {name: "w", kind: "dir"}`,
		},
		{
			name: "file in the folder of the engine", wantErr: "the runtime writes to this path of the home",
			sandbox: `image: from: "x", user: {name: "a", home: "/home/a"}, files: "/home/a/.config/containers/x": content: "x"`,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			s, err := tryDecode(t, `name: "x", volumes: w: kind: "dir", sandbox: {`+tt.sandbox+`}`)
			if tt.wantErr != "" {
				if err == nil || !strings.Contains(err.Error(), tt.wantErr) {
					t.Fatalf("error %v, want %q", err, tt.wantErr)
				}

				return
			}

			if err != nil {
				t.Fatal(err)
			}

			if s.Sandbox.Login() != tt.login || s.Sandbox.Account() != tt.account {
				t.Errorf("login %q, account %+v", s.Sandbox.Login(), s.Sandbox.Account())
			}
		})
	}
}

// The managed image has one user: another one is an error, not a sandbox that
// cannot log in.
func TestUserOfTheManagedImage(t *testing.T) {
	head := "import \"la-boiste.dev/boiste/mise\"\nname: \"x\"\nsandbox: mise.#Sandbox & "

	if s, err := tryDecode(t, head+"{}"); err != nil || s.Sandbox.User != nil {
		t.Errorf("no user: %v, want no error and no field", err)
	}

	if _, err := tryDecode(t, head+`{user: {name: "node", home: "/home/node"}}`); err == nil {
		t.Error("another user: error expected")
	}
}
