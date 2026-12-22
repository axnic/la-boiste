package render

import (
	"context"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"strings"
)

// Pele (a Mermaid renderer for Node) draws the SVG of a diagram. It reads the
// diagram a little differently from Mermaid: forPele and peleTheme adapt the
// text and the SVG.

// Errors of SVG: what it needs is not on the Host.
var (
	// ErrNoNode: the node command is not found.
	ErrNoNode = errors.New("render: node not found")
	// ErrNoPele: the npm package pele is not found.
	ErrNoPele = errors.New("render: npm package pele not found")
)

// peleScript reads a diagram on its input and writes the SVG.
const peleScript = `import {pathToFileURL} from "node:url";
import fs from "node:fs";
const {render} = await import(pathToFileURL(process.env.PELE_JS).href);
process.stdout.write(render(fs.readFileSync(0, "utf8")).svg);`

// SVG draws a Mermaid diagram (see Mermaid) as SVG, for a dark or a light
// background. It runs Pele, which needs Node and the npm package "pele" (npm
// install -g pele); LB_PELE_ROOT names another node_modules folder. It returns
// ErrNoNode or ErrNoPele when one is missing.
func SVG(ctx context.Context, mermaid string, dark bool) (string, error) {
	node, err := exec.LookPath("node")
	if err != nil {
		return "", fmt.Errorf("draw svg: %w", ErrNoNode)
	}

	root := os.Getenv("LB_PELE_ROOT")
	if root == "" {
		out, err := exec.CommandContext(ctx, "npm", "root", "-g").Output()
		if err != nil {
			return "", fmt.Errorf("draw svg: %w: npm root -g: %w", ErrNoPele, err)
		}

		root = strings.TrimSpace(string(out))
	}

	js := filepath.Join(root, "pele", "dist", "pele.js")
	if _, err := os.Stat(js); err != nil {
		return "", fmt.Errorf("draw svg: %w: %w", ErrNoPele, err)
	}

	cmd := exec.CommandContext(ctx, node, "--input-type=module", "-e", peleScript)

	cmd.Env = append(os.Environ(), "PELE_JS="+js)
	cmd.Stdin = strings.NewReader(forPele(mermaid))

	out, err := cmd.Output()
	if err != nil {
		return "", fmt.Errorf("pele: %w", err)
	}

	return peleTheme(string(out), dark), nil
}

var (
	reNodeLabel = regexp.MustCompile("(?s)(label: \")`(.*?)`(\" \\})")
	reEdgeLabel = regexp.MustCompile(`(<g class="pele-edge-label"[^>]*><rect [^>]*?)rx="3"( fill="var\(--_bg\)")`)
)

// forPele drops the backticks of the node labels (Pele shows them, and reads
// the bold without them; a link needs them) and asks for right-angled links.
func forPele(diagram string) string {
	d := reNodeLabel.ReplaceAllString(diagram, "$1$2$3")

	return strings.Replace(d, "flowchart LR", "flowchart LR\n  linkStyle default interpolate step", 1)
}

// peleTheme gives the label of a link a rounded border, and the colours of a
// dark or a light background. The SVG has no background of its own.
func peleTheme(svg string, dark bool) string {
	svg = reEdgeLabel.ReplaceAllString(svg, `${1}rx="9"${2} stroke="var(--_b)"`)

	vars := "--pele-bg:#ffffff;--pele-fg:#1f1f1f;--pele-muted:#6e6e6e;--pele-line:#1f1f1f;--pele-surface:#f3f3f3;--pele-surface-alt:#e6e6e6;--pele-border:#8a8a8a;"
	if dark {
		vars = "--pele-bg:#1c1c1c;--pele-fg:#e6e6e6;--pele-muted:#a0a0a0;--pele-line:#cfcfcf;--pele-surface:#2b2b2b;--pele-surface-alt:#3a3a3a;--pele-border:#6e6e6e;"
	}

	return strings.Replace(svg, `style="`, `style="`+vars, 1)
}
