package mcp

import (
	"golang.org/x/text/message"

	"github.com/axnic/boiste/internal/i18n"
)

// printer is p, or the French printer when the caller set none.
func printer(p *message.Printer) *message.Printer {
	if p == nil {
		return i18n.Default()
	}

	return p
}
