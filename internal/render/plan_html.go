package render

import (
	_ "embed"
	"fmt"
	"html"
	"regexp"
	"strings"
)

// Pele (a Mermaid renderer for the browser, MIT) draws the diagram. Its script
// is in the page that HTML writes, so the page needs no network and no Node.
// This is Pele 1.13.0 (dist/pele.global.js of the npm package "pele"): to
// update it, copy that file here and check "la-boiste plan --format html".
//
//go:embed pele.global.js
var peleJS string

// forPele drops the backticks of the node labels (Pele shows them, and reads
// the bold without them; a link needs them) and asks for right-angled links.
func forPele(diagram string) string {
	d := reNodeLabel.ReplaceAllString(diagram, "$1$2$3")

	return strings.Replace(d, "flowchart LR", "flowchart LR\n  linkStyle default interpolate step", 1)
}

var reNodeLabel = regexp.MustCompile("(?s)(label: \")`(.*?)`(\" \\})")

// The colours of the diagram, for a light and for a dark page.
const (
	peleLight = "--pele-bg:#ffffff;--pele-fg:#1f1f1f;--pele-muted:#6e6e6e;--pele-line:#1f1f1f;--pele-surface:#f3f3f3;--pele-surface-alt:#e6e6e6;--pele-border:#8a8a8a;"
	peleDark  = "--pele-bg:#1c1c1c;--pele-fg:#e6e6e6;--pele-muted:#a0a0a0;--pele-line:#cfcfcf;--pele-surface:#2b2b2b;--pele-surface-alt:#3a3a3a;--pele-border:#6e6e6e;"
)

// htmlPage is the page: the diagram text (escaped), the colours, the script
// of Pele, and the call that draws the diagram. A label of a link gets a
// rounded border. The round ends of Pele would fill the gaps of a dashed line.
const htmlPage = `<!doctype html>
<html lang="en">
<head>
<meta charset="utf-8">
<meta name="viewport" content="width=device-width, initial-scale=1">
<title>la boiste plan</title>
<style>
body{margin:0;padding:1rem;background:var(--pele-bg);}
#plan{overflow:auto;}
#plan svg{max-width:100%%;height:auto;}
#plan .pele-edge{stroke-linecap:butt;}
:root{%s}
</style>
</head>
<body>
<pre id="diagram" hidden>%s</pre>
<div id="plan"></div>
<script>%s</script>
<script>
try {
  const text = document.getElementById("diagram").textContent;
  document.getElementById("plan").innerHTML = pele.render(text).svg
    .replace(/(<g class="pele-edge-label"[^>]*><rect [^>]*?)rx="3"( fill="var\(--_bg\)")/g, '$1rx="9"$2 stroke="var(--_b)"');
  // Pele draws all the arrowheads for a normal line (3 px). For a wider one, make
  // the arrowhead larger from its tip, and stop the line at its base.
  for (const edge of document.querySelectorAll("#plan .pele-edge")) {
    const width = parseFloat(edge.style.strokeWidth), [line, head] = edge.querySelectorAll("path");
    if (!(width > 3) || !head) continue;
    const [x, y, ax, ay, bx, by] = head.getAttribute("d").match(/-?[\d.]+/g).map(Number);
    const dx = x - (ax + bx) / 2, dy = y - (ay + by) / 2, size = Math.hypot(dx, dy);
    const points = line.getAttribute("d"), [px, py, ex, ey] = points.match(/-?[\d.]+/g).slice(-4).map(Number);
    const scale = Math.min(width / 3, 1 + Math.hypot(ex - px, ey - py) / size); // not longer than the last segment
    head.setAttribute("transform", "translate(" + x + " " + y + ") scale(" + scale + ") translate(" + -x + " " + -y + ")");
    line.setAttribute("d", points.replace(/[^L]*$/, (ex - dx * (scale - 1)) + "," + (ey - dy * (scale - 1))));
  }
} catch (e) {
  document.getElementById("plan").textContent = "Cannot draw the plan: " + e.message;
}
</script>
</body>
</html>
`

// HTML writes a Mermaid diagram (see Mermaid) as a page that draws it, for a
// dark or a light background. The page holds everything it needs: Pele is in
// it, and it loads nothing from the network.
func HTML(mermaid string, dark bool) string {
	colors := peleLight
	if dark {
		colors = peleDark
	}

	return fmt.Sprintf(htmlPage, colors, html.EscapeString(forPele(mermaid)), peleJS)
}
