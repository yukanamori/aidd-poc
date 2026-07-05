// G5.5: docs/**/*.md 内の mermaid コードブロックを抽出し、mermaid本体のパーサで
// 構文検証する。1つでも不正なら exit 1。
import { readFileSync, readdirSync, statSync } from "node:fs";
import { join, dirname, resolve } from "node:path";
import { fileURLToPath } from "node:url";
import { JSDOM } from "jsdom";

const dom = new JSDOM("<!DOCTYPE html><body></body>");
globalThis.window = dom.window;
globalThis.document = dom.window.document;
Object.defineProperty(globalThis, "navigator", { value: dom.window.navigator, configurable: true });
globalThis.DOMPurify = { sanitize: (x) => x, addHook: () => {} };

const mermaid = (await import("mermaid")).default;
mermaid.initialize({ startOnLoad: false, securityLevel: "loose" });

const root = resolve(dirname(fileURLToPath(import.meta.url)), "..", "..");

function mdFiles(dir) {
  const out = [];
  for (const e of readdirSync(dir)) {
    if (e === "node_modules") continue;
    const p = join(dir, e);
    const s = statSync(p);
    if (s.isDirectory()) out.push(...mdFiles(p));
    else if (e.endsWith(".md")) out.push(p);
  }
  return out;
}

const targets = [...mdFiles(join(root, "docs"))];
for (const f of ["README.md", "plan.md", "retrospective.md"]) {
  try { statSync(join(root, f)); targets.push(join(root, f)); } catch {}
}

let blocks = 0, errors = 0;
for (const file of targets) {
  const text = readFileSync(file, "utf8");
  const re = /^```mermaid\n([\s\S]*?)^```/gm;
  let m;
  while ((m = re.exec(text)) !== null) {
    blocks++;
    try {
      await mermaid.parse(m[1]);
    } catch (e) {
      errors++;
      console.error(`NG: ${file} のmermaidブロック#${blocks}: ${String(e.message ?? e).split("\n")[0]}`);
    }
  }
}
console.log(`checked ${blocks} mermaid blocks in ${targets.length} md files, errors=${errors}`);
process.exit(errors ? 1 : 0);
