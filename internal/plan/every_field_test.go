package plan

import (
	"fmt"
	"reflect"
	"slices"
	"strings"
	"testing"

	"la-boiste/internal/config"
	"la-boiste/internal/config/lockfile"
)

const (
	keyA = "ssh-ed25519 AAAAC3NzaC1lZDI1NTE5AAAAIAABAgMEBQYHCAkKCwwNDg8QERITFBUWFxgZGhscHR4f"
	keyB = "ssh-ed25519 AAAAC3NzaC1lZDI1NTE5AAAAIB8eHRwbGhkYFxYVFBMSERAPDg0MCwoJCAcGBQQDAgEA"
)

// noChange is the fields that a change of the configuration does not need to
// validate, with the reason. Add a field here only when it changes nothing.
var noChange = map[string]string{
	"Name":                                          "another name is another environment",
	"Toolset.MCP.AllowOutbound":                     "Decode merges it in the servers",
	"Sandbox.Image.Dockerfile.Inline":               "a build: validated by the hash of its inputs",
	"Sandbox.Strict":                                "only the result counts: strict_hostnames",
	"Volumes[].Name":                                "the key of the volume",
	"Sandbox.Mounts[/data].Kind":                    "in the volume",
	"Toolset.MCP.Servers[host].AllowOutbound":       "a Host server has no filter",
	"Toolset.MCP.Servers[host].DenyOutbound":        "a Host server has no filter",
	"Toolset.MCP.Servers[host].Profiles":            "a Host server has no filter",
	"Toolset.MCP.Servers[host].AllowPrivateDomains": "a Host server has no filter",
	"Toolset.MCP.Servers[host].Resources":           "a Host server has no machine",
	"Toolset.MCP.Servers[host].Strict":              "a Host server has no filter",
	"Toolset.MCP.Servers[built].Strict":             "only the result counts: strict_hostnames",
	"Toolset.MCP.Servers[vm].Strict":                "only the result counts: strict_hostnames",
}

// Every change of the configuration needs a validation. This test changes each
// field of a full configuration, one at a time: a new field that the plan does
// not hold fails here.
func TestEveryFieldIsAChange(t *testing.T) {
	const full = `{
		"name": "demo",
		"allowOutbound": {"root.example.com": true},
		"volumes": {"data": {"name": "data", "kind": "disk", "size": "2G"}},
		"sandbox": {
			"image": {"from": {"dockerfile": {"inline": "FROM scratch", "context": "/c", "target": "t", "args": {"A": "1"}}},
				"build": {"resources": {"cpus": 2, "memory": "4G", "disk": "32G"}, "allowOutbound": {"b.example.com": true}, "secrets": {"NPM": {"from": {"env": "NPM"}}}}},
			"containerEngine": "podman", "user": {"name": "node", "home": "/home/node", "uid": 1000, "gid": 1000},
			"allowOutbound": {"a.example.com": true}, "allowPrivateDomains": true,
			"resources": {"cpus": 2, "memory": "2G", "disk": "9G"},
			"knownHosts": {"given.example.com": "` + keyA + `"},
			"sshAgent": {"key": "` + keyA + `"},
			"files": {"/etc/f": {"content": "k={{lit}}", "mode": "0644", "values": {"src": {"from": {"file": "/k"}}, "lit": "x"}}},
			"provision": {"a": {"run": "echo a", "optional": true}},
			"reminders": {"c": {"title": "t", "on": {"check": "true"}, "message": "m"}, "f": {"title": "t", "on": {"firstStart": true}, "message": "m"}},
			"env": {"TOKEN": {"from": {"command": "c"}}, "MODE": "dev"},
			"secrets": {"API": {"from": {"file": "/k"}, "sendTo": {"api.example.com": true}}},
			"mounts": {"/data": {"name": "data", "kind": "disk", "mode": "ro"}, "/file": {"kind": "file", "path": "/x", "mode": "ro"}}
		},
		"toolset": {
			"registries": {"ghcr.io": {"username": "me", "push": {"me/app": true}, "password": {"from": {"env": "P"}}}},
			"mcp": {"servers": {
				"vm": {"image": {"from": "alpine:3"}, "command": "srv", "transport": "streamable-http", "port": 80, "path": "/mcp", "resources": {"cpus": 1, "memory": "512M"}, "env": {"A": "1"}},
				"built": {"image": {"from": {"dockerfile": {"path": "/c/Dockerfile"}}}},
				"host": {"command": "srv", "dir": "/w", "transport": "streamable-http", "port": 81, "path": "/mcp", "env": {"A": "1"}}
			}}
		}
	}`

	lk := &lockfile.Lock{}

	if n := len(Changes(specJSON(t, full), specJSON(t, full), lk)); n != 0 {
		t.Fatalf("%d changes against itself", n)
	}

	fields := 0
	set := map[string]bool{} // each text field of a type: whether the full configuration sets it
	unused := map[string]string{}

	for path, reason := range noChange {
		unused[path] = reason
	}

	// Each pass changes one field of a new copy: the n-th one that walk meets.
	for n := 0; ; n++ {
		s := specJSON(t, full)
		w := &fieldWalk{target: n, set: set}

		w.walk(reflect.ValueOf(s).Elem(), "")

		if w.changed == "" {
			break
		}

		fields++

		if exempt := exemption(w.changed); exempt != "" {
			delete(unused, exempt)

			continue
		}

		if len(Changes(s, specJSON(t, full), lk)) == 0 {
			t.Errorf("%s: its change needs no validation", w.changed)
		}
	}

	if fields < 60 {
		t.Errorf("only %d fields changed: the walk misses some", fields)
	}

	// The walk skips an empty text: each one must have a value somewhere.
	for name, ok := range set {
		if !ok {
			t.Errorf("the full configuration does not set %s: give it a value", name)
		}
	}

	for path := range unused {
		t.Errorf("noChange has %s, which is not a field", path)
	}
}

func exemption(path string) string {
	for p := range noChange {
		if path == p || strings.HasPrefix(path, p+".") || strings.HasPrefix(path, p+"[") {
			return p
		}

		if head, tail, ok := strings.Cut(p, "[]"); ok && strings.HasPrefix(path, head+"[") && strings.HasSuffix(path, "]"+tail) {
			return p
		}
	}

	return ""
}

// fieldWalk changes the target-th field that it meets, in a fixed order.
type fieldWalk struct {
	target, seen int
	changed      string
	set          map[string]bool
}

func (w *fieldWalk) hit(path string) bool {
	w.seen++
	if w.changed != "" || w.seen-1 != w.target {
		return false
	}

	w.changed = path

	return true
}

func (w *fieldWalk) walk(v reflect.Value, path string) {
	switch v.Kind() { //nolint:exhaustive // the kinds of config.Spec; another one fails
	case reflect.Struct:
		for i := range v.NumField() {
			f := v.Type().Field(i)

			sub := path
			if !f.Anonymous {
				sub = strings.TrimPrefix(path+"."+f.Name, ".")
			}

			if f.Type.Kind() == reflect.String {
				name := v.Type().Name() + "." + f.Name
				w.set[name] = w.set[name] || v.Field(i).String() != ""
			}

			w.walk(v.Field(i), sub)
		}
	case reflect.Pointer:
		if !v.IsNil() {
			w.walk(v.Elem(), path)
		} else if v.Type().Elem().Kind() == reflect.Bool && w.hit(path) {
			v.Set(reflect.New(v.Type().Elem()))
		}
	case reflect.Map:
		keys := v.MapKeys()
		slices.SortFunc(keys, func(a, b reflect.Value) int { return strings.Compare(a.String(), b.String()) })

		for _, k := range keys {
			sub := fmt.Sprintf("%s[%s]", path, k)
			if w.hit(sub + " removed") {
				v.SetMapIndex(k, reflect.Value{})

				return
			}

			c := reflect.New(v.Type().Elem()).Elem()
			c.Set(v.MapIndex(k))
			w.walk(c, sub)
			v.SetMapIndex(k, c)
		}
	case reflect.Slice:
		if w.hit(path) {
			v.Set(reflect.Append(v, reflect.ValueOf("new.example.com")))
		}
	case reflect.String:
		// A source has one field: the others are empty, and stay so.
		if v.String() != "" && w.hit(path) {
			v.SetString(map[string]string{keyA: keyB, "ro": "rw"}[v.String()])

			if v.String() == "" {
				v.SetString("changed")
			}
		}
	case reflect.Uint32:
		if w.hit(path) {
			v.SetUint(v.Uint() + 1)
		}
	case reflect.Int:
		if w.hit(path) {
			v.SetInt(v.Int() + 1)
		}
	case reflect.Bool:
		if w.hit(path) {
			v.SetBool(!v.Bool())
		}
	default:
		panic("fieldWalk: " + path + ": a kind that the test does not know: " + v.Kind().String())
	}
}

// The plan says that a hidden literal changed, and never holds it.
func TestHiddenLiteral(t *testing.T) {
	spec := func(v string) *config.Spec {
		return specJSON(t, `{"name": "demo", "sandbox": {"files": {"/f": {"content": "{{v}}", "values": {"v": "`+v+`"}}}}}`)
	}

	got := Changes(spec("s3cret-new"), spec("s3cret-old"), &lockfile.Lock{})
	if len(got) != 1 || !got[0].Hidden() {
		t.Fatalf("changes %+v, want one with a hidden literal", got)
	}

	if c := got[0].Canonical(); strings.Contains(c, "s3cret") {
		t.Errorf("the canonical form holds the literal: %s", c)
	}
}
