package main

import (
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"testing"
)

func TestRunPorts(t *testing.T) {
	t.Parallel()

	proc := t.TempDir()
	write := func(name, content string) {
		path := filepath.Join(proc, name)
		if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
			t.Fatal(err)
		}

		if err := os.WriteFile(path, []byte(content), 0o600); err != nil {
			t.Fatal(err)
		}
	}
	socket := func(pid, inode int) {
		dir := filepath.Join(proc, strconv.Itoa(pid), "fd")
		if err := os.MkdirAll(dir, 0o755); err != nil {
			t.Fatal(err)
		}

		if err := os.Symlink("socket:["+strconv.Itoa(inode)+"]", filepath.Join(dir, strconv.Itoa(inode))); err != nil {
			t.Fatal(err)
		}
	}
	line := func(address, state string, inode int) string {
		return "0: " + address + " 00000000:0000 " + state + " 0:0 0:0 0 0 0 " + strconv.Itoa(inode) + " 1\n"
	}

	// 127.0.0.1:6800, 0.0.0.0:3000, a relay on 5000, 10.0.0.2:9000, a connection.
	write("net/tcp", "header\n"+line("0100007F:1A90", "0A", 1)+line("00000000:0BB8", "0A", 2)+
		line("0100007F:1388", "0A", 3)+line("0200000A:2328", "0A", 4)+line("0100007F:1F90", "01", 5))
	// [::1]:4000
	write("net/tcp6", line("00000000000000000000000001000000:0FA0", "0A", 6))
	write("20/cmdline", "/usr/bin/node\x00--max-mem=1\x00/home/agent/server.js\x00--a=1\n2\x00")
	socket(20, 1)
	write("30/cmdline", "node\x00worker\x00")
	socket(30, 1)
	write("40/cmdline", "/opt/lb/lbguest\x00relay-tcp\x00127.0.0.1:5000\x007000\x00")

	var out strings.Builder
	if err := runPorts(&out, proc); err != nil {
		t.Fatal(err)
	}

	want := "3000\t0\t\n4000\t0\t\n6800\t20\tnode server.js --a=1 2\n"
	if out.String() != want {
		t.Errorf("runPorts = %q; want %q", out.String(), want)
	}
}
