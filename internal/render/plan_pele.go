package render

import (
	"regexp"
	"strings"
)

// Pele (a Mermaid renderer for Node) reads the diagram a little differently
// from Mermaid: ForPele and PeleTheme adapt the text and the SVG.

var (
	reNodeLabel = regexp.MustCompile("(?s)(label: \")`(.*?)`(\" \\})")
	reEdgeLabel = regexp.MustCompile(`(<g class="pele-edge-label"[^>]*><rect [^>]*?)rx="3"( fill="var\(--_bg\)")`)
)

// ForPele drops the backticks of the node labels (Pele shows them, and reads
// the bold without them; a link needs them) and asks for right-angled links.
func ForPele(diagram string) string {
	d := reNodeLabel.ReplaceAllString(diagram, "$1$2$3")

	return strings.Replace(d, "flowchart LR", "flowchart LR\n  linkStyle default interpolate step", 1)
}

// PeleTheme gives the label of a link a rounded border, and the colours of a
// dark or a light background. The SVG has no background of its own.
func PeleTheme(svg string, dark bool) string {
	svg = reEdgeLabel.ReplaceAllString(svg, `${1}rx="9"${2} stroke="var(--_b)"`)

	vars := "--pele-bg:#ffffff;--pele-fg:#1f1f1f;--pele-muted:#6e6e6e;--pele-line:#1f1f1f;--pele-surface:#f3f3f3;--pele-surface-alt:#e6e6e6;--pele-border:#8a8a8a;"
	if dark {
		vars = "--pele-bg:#1c1c1c;--pele-fg:#e6e6e6;--pele-muted:#a0a0a0;--pele-line:#cfcfcf;--pele-surface:#2b2b2b;--pele-surface-alt:#3a3a3a;--pele-border:#6e6e6e;"
	}

	return strings.Replace(svg, `style="`, `style="`+vars, 1)
}
