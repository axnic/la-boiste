package main

import (
	"fmt"
	"net"
	"time"

	"la-boiste/experimentations/hostchannel/internal/vm"
	experiment "la-boiste/experimentations/sdk"
)

// mcpVM starts the MCP VM: the reference MCP server in HTTP mode (guest port
// 3001) and in stdio mode behind socat, one process per connection (guest
// port 3002). Both ports are published on 127.0.0.1 of the host. The MCP VM
// has public egress (npm, apk); the agent VM does not need it.
func (b *base) mcpVM(e *experiment.E, tag string) (v *vm.VM, httpPort, stdioPort int, err error) {
	if httpPort, err = freePort(); err != nil {
		return
	}
	if stdioPort, err = freePort(); err != nil {
		return
	}
	name := vm.Prefix + "mcp-" + tag
	vm.Remove(bg, name) //nolint:errcheck // left by a crashed run
	v, err = vm.Create(bg, e, vm.Options{Name: name, Image: vm.NodeImage, MemoryMiB: 1024, Public: true,
		Publish: map[int]int{mcpGuestHTTP: httpPort, mcpGuestStdio: stdioPort}})
	if err != nil {
		return
	}
	b.onCleanup(func() {
		if err := v.Delete(bg); err != nil {
			e.Warn("cleanup: %v", err)
		}
	})
	steps := []string{
		"apk add --no-cache socat >/dev/null && npm install -g --silent " + mcpPackage + " >/dev/null 2>&1 && which mcp-server-everything",
		fmt.Sprintf("(HOST=0.0.0.0 PORT=%d mcp-server-everything streamableHttp > /var/log/mcp-http.log 2>&1 &)", mcpGuestHTTP),
		fmt.Sprintf("(socat TCP-LISTEN:%d,fork,reuseaddr EXEC:'mcp-server-everything stdio' > /var/log/mcp-stdio.log 2>&1 &)", mcpGuestStdio),
	}
	for _, s := range steps {
		if _, err = b.vmOK(e, v, s); err != nil {
			return
		}
	}
	_, err = waitUntil(90*time.Second, time.Second, func() error {
		c, err := net.DialTimeout("tcp", fmt.Sprintf("127.0.0.1:%d", httpPort), 2*time.Second)
		if err != nil {
			return err
		}
		c.Close()
		return nil
	})
	e.Log("mcp vm %s: http on 127.0.0.1:%d, stdio on 127.0.0.1:%d", name, httpPort, stdioPort)
	return
}

func freePort() (int, error) {
	ln, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		return 0, err
	}
	defer ln.Close()
	return ln.Addr().(*net.TCPAddr).Port, nil
}
