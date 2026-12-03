# What mermaid.js 11.16.0 reads

A note's Mermaid diagram is drawn by this package on the desktop and by
mermaid.js 11.16.0 everywhere else (Kvit Works' phone pages, GitHub). A
diagram that one reads and the other refuses looks fine in one place and
shows "Syntax error in text" in the other, so `mermaid.Parse` is held to
mermaid.js's verdicts: it reports an error exactly where mermaid.js's
`mermaid.parse` throws. `mermaidjs_test.go` reads the two files here.

| File | What it holds | Where its verdicts come from |
|---|---|---|
| `mermaidjs-verdicts.json` | 70 constructs of the kinds AI agents write: 59 that mermaid.js reads, 11 that it refuses | mermaid.js 11.16.0 run in Node on 2026-12-03, from Kvit Works' request `docs/proposals/mermaid-parity-kvit-notes-request.md` |
| `mermaidjs-grammar-cases.json` | 37 constructs next to those, decided by the same rules: empty and stray brackets, quotes and brackets in edge labels and subgraph titles, keywords where a node id goes, `%%` comments after a statement, `;` in class diagrams | mermaid.js 11.16.0 run in Node on 2026-12-03, with the script below |

Each entry maps a name to `{"source": …, "mermaidjs": "ok" | "error"}`, the
source being the whole diagram.

## Taking the verdicts from mermaid.js

mermaid.js runs in Node with jsdom standing in for the browser. In an empty
scratch folder:

```sh
npm install mermaid@11.16.0 jsdom
jq 'map_values(.source)' mermaidjs-grammar-cases.json > cases.json
node verdicts.mjs . cases.json
```

with this as `verdicts.mjs`. It prints `ok` or `error` for each case, to be
compared with the file's `mermaidjs` values.

```js
// node verdicts.mjs <folder holding node_modules> <cases.json>
// cases.json maps each name to a whole diagram source.
import fs from 'fs';
import path from 'path';
import { pathToFileURL } from 'url';
const [modules, casesFile] = process.argv.slice(2);
const from = (p) => pathToFileURL(path.resolve(modules, 'node_modules', p)).href;
const { JSDOM } = await import(from('jsdom/lib/api.js'));
const dom = new JSDOM('<!doctype html><html><body></body></html>');
globalThis.window = dom.window;
globalThis.document = dom.window.document;
const { default: mermaid } = await import(from('mermaid/dist/mermaid.core.mjs'));
mermaid.initialize({ startOnLoad: false, securityLevel: 'strict' });
const cases = JSON.parse(fs.readFileSync(casesFile, 'utf8'));
for (const name of Object.keys(cases).sort()) {
  try {
    await mermaid.parse(cases[name]);
    console.log('ok    ', name);
  } catch (e) {
    const lines = String(e.message || e).split('\n');
    console.log('error ', name, '|', lines[lines.length - 1].slice(0, 80));
  }
}
```

`mermaid.parse` checks the grammar only; it is the check the "Syntax error in
text" picture comes from. When a verdict there differs from the file, the
file and `mermaidjs.go` are corrected together.
