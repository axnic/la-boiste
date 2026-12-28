package main

import (
	"cmp"
	"encoding/hex"
	"fmt"
	"io"
	"maps"
	"net"
	"net/netip"
	"os"
	"path/filepath"
	"slices"
	"strconv"
	"strings"

	"la-boiste/internal/runtime/guestproto"
)

// runPorts writes one line "PORT<tab>PID<tab>COMMAND" for each TCP port that
// "localhost" reaches in the MicroVM, by port. PID is 0 and COMMAND is empty
// for a process of another user. proc is /proc. The ports of the relays of
// lbguest are not in the list: they are the ones of la boiste.
func runPorts(w io.Writer, proc string) error {
	inodes, err := listeningSockets(proc)
	if err != nil {
		return err
	}

	ports, commands, own, err := owners(proc, inodes)
	if err != nil {
		return err
	}

	for _, port := range own {
		delete(ports, port)
	}

	for _, port := range slices.SortedFunc(maps.Keys(ports), cmp.Compare[uint16]) {
		pid := ports[port]

		// One line for each port, whatever the arguments hold.
		command := strings.NewReplacer("\n", " ", "\t", " ", "\r", " ").Replace(shortCommand(commands[pid]))

		if _, err := fmt.Fprintf(w, "%d\t%d\t%s\n", port, pid, command); err != nil {
			return fmt.Errorf("write the ports: %w", err)
		}
	}

	return nil
}

// shortCommand says which program argv runs, in few characters: no option of
// the interpreter before the script, and the name of a file, not its path.
func shortCommand(argv []string) string {
	if len(argv) == 0 {
		return ""
	}

	args := argv[1:]
	for len(args) > 0 && strings.HasPrefix(args[0], "-") {
		args = args[1:]
	}

	short := []string{filepath.Base(argv[0])}

	for _, a := range args {
		if filepath.IsAbs(a) {
			a = filepath.Base(a)
		}

		short = append(short, a)
	}

	return strings.Join(short, " ")
}

// listeningSockets gives the port of each listening socket that "localhost"
// reaches, by inode.
func listeningSockets(proc string) (map[string]uint16, error) {
	inodes := map[string]uint16{}

	for _, name := range []string{"tcp", "tcp6"} {
		table, err := os.ReadFile(filepath.Join(proc, "net", name))
		if err != nil {
			if name == "tcp6" && os.IsNotExist(err) { // a kernel with no IPv6
				continue
			}

			return nil, fmt.Errorf("read the sockets: %w", err)
		}

		for line := range strings.Lines(string(table)) {
			// sl local_address rem_address st queues timer retrnsmt uid timeout inode
			if f := strings.Fields(line); len(f) > 9 && f[3] == "0A" { // LISTEN
				if port, ok := localPort(f[1]); ok {
					inodes[f[9]] = port
				}
			}
		}
	}

	return inodes, nil
}

// owners reads the processes: the one of each port of inodes (0 when not
// known), its command line, and the ports of the relays of lbguest.
func owners(proc string, inodes map[string]uint16) (ports map[uint16]int, commands map[int][]string, own []uint16, err error) {
	ports, commands = map[uint16]int{}, map[int][]string{}
	for _, port := range inodes {
		ports[port] = 0
	}

	processes, err := filepath.Glob(filepath.Join(proc, "[0-9]*"))
	if err != nil {
		return nil, nil, nil, fmt.Errorf("list the processes: %w", err)
	}

	for _, dir := range processes {
		pid, err := strconv.Atoi(filepath.Base(dir))
		if err != nil {
			continue
		}

		// A process can end while we read it: it then has no line, or no name.
		cmdline, _ := os.ReadFile(filepath.Join(dir, "cmdline"))
		argv := strings.Split(strings.TrimRight(string(cmdline), "\x00"), "\x00")

		if port, ok := relayPort(argv); ok {
			own = append(own, port)
		}

		for _, port := range socketPorts(dir, inodes) {
			// The oldest process is the server, the others are its workers.
			if ports[port] == 0 || pid < ports[port] {
				ports[port], commands[pid] = pid, argv
			}
		}
	}

	return ports, commands, own, nil
}

// socketPorts are the ports of inodes that the process of dir listens on. The
// descriptors of a process of another user are refused: it has none.
func socketPorts(dir string, inodes map[string]uint16) []uint16 {
	fds, _ := os.ReadDir(filepath.Join(dir, "fd"))

	var ports []uint16

	for _, fd := range fds {
		link, _ := os.Readlink(filepath.Join(dir, "fd", fd.Name()))

		inode, isSocket := strings.CutPrefix(link, "socket:[")
		if port, ok := inodes[strings.TrimSuffix(inode, "]")]; isSocket && ok {
			ports = append(ports, port)
		}
	}

	return ports
}

// localPort reads an address "HEXIP:HEXPORT" of /proc/net/tcp, and reports that
// "localhost" reaches it. Each group of 4 bytes is in the order of the CPU,
// which is little-endian on arm64 and amd64.
func localPort(address string) (uint16, bool) {
	h, p, _ := strings.Cut(address, ":")

	raw, err := hex.DecodeString(h)
	if err != nil || len(raw)%4 != 0 {
		return 0, false
	}

	for i := 0; i < len(raw); i += 4 {
		slices.Reverse(raw[i : i+4])
	}

	ip, ok := netip.AddrFromSlice(raw)
	port, err := strconv.ParseUint(p, 16, 16)

	return uint16(port), ok && err == nil && (ip.Unmap().IsLoopback() || ip.Unmap().IsUnspecified())
}

// relayPort is the port that the lbguest process of argv listens on for
// la boiste, when it is a TCP relay.
func relayPort(argv []string) (uint16, bool) {
	if len(argv) < 3 || filepath.Base(argv[0]) != "lbguest" {
		return 0, false
	}

	var port string

	switch {
	case argv[1] == guestproto.RelayTCP:
		_, port, _ = net.SplitHostPort(argv[2])
	case argv[1] == guestproto.MCP && len(argv) > 3 && argv[2] == guestproto.MCPRelay:
		port = argv[3]
	}

	n, err := strconv.ParseUint(port, 10, 16)

	return uint16(n), err == nil
}
