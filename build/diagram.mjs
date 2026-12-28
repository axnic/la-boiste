// Draws every Mermaid file of a folder as an SVG file with Pele, on a white background.
// Usage: node build/diagram.mjs <node_modules of pele> <folder of .mmd files>
import fs from "node:fs";
import path from "node:path";
import { pathToFileURL } from "node:url";

const [root, dir] = process.argv.slice(2);
const { render } = await import(pathToFileURL(`${root}/pele/dist/pele.js`).href);

// The palette of internal/render/plan_pele.go, light. The SVG has no background of its own: add one.
const light =
  "--pele-bg:#ffffff;--pele-fg:#1f1f1f;--pele-muted:#6e6e6e;--pele-line:#1f1f1f;--pele-surface:#f3f3f3;--pele-surface-alt:#e6e6e6;--pele-border:#8a8a8a;";

for (const file of fs
  .readdirSync(dir)
  .filter((f) => f.endsWith(".mmd"))
  .sort()) {
  const svg = render(fs.readFileSync(path.join(dir, file), "utf8")).svg.replace(
    'style="',
    `style="${light}background:#ffffff;`,
  );
  fs.writeFileSync(path.join(dir, file.replace(/\.mmd$/, ".svg")), svg);
  console.log(file);
}
