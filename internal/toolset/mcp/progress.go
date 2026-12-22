package mcp

import (
	"fmt"

	"github.com/modelcontextprotocol/go-sdk/mcp"
)

type ptok struct {
	ss  *mcp.ServerSession
	tok any
}

func (a *Aggregator) newPT(ss *mcp.ServerSession, tok any) string {
	a.mu.Lock()
	defer a.mu.Unlock()

	a.ptN++
	k := fmt.Sprintf("lb-af-pt-%d", a.ptN)
	a.ptoks[k] = ptok{ss: ss, tok: tok}

	return k
}

func (a *Aggregator) dropPT(k string) {
	a.mu.Lock()
	delete(a.ptoks, k)
	a.mu.Unlock()
}
