// Draws a Mermaid file as two SVG files with Pele: <out>.svg (light) and <out>.dark.svg.
// Usage: node build/diagram.mjs <node_modules of pele> <diagram.mmd> <out without extension>
import fs from "node:fs";
import {pathToFileURL} from "node:url";

const [root, input, out] = process.argv.slice(2);
const {render} = await import(pathToFileURL(`${root}/pele/dist/pele.js`).href);
const svg = render(fs.readFileSync(input, "utf8")).svg;

// Same palette as internal/render/plan_pele.go; the SVG has no background of its own.
const light = "--pele-bg:#ffffff;--pele-fg:#1f1f1f;--pele-muted:#6e6e6e;--pele-line:#1f1f1f;--pele-surface:#f3f3f3;--pele-surface-alt:#e6e6e6;--pele-border:#8a8a8a;";
const dark = "--pele-bg:#1c1c1c;--pele-fg:#e6e6e6;--pele-muted:#a0a0a0;--pele-line:#cfcfcf;--pele-surface:#2b2b2b;--pele-surface-alt:#3a3a3a;--pele-border:#6e6e6e;";
fs.writeFileSync(`${out}.svg`, svg.replace('style="', `style="${light}`));
fs.writeFileSync(`${out}.dark.svg`, svg.replace('style="', `style="${dark}`));
