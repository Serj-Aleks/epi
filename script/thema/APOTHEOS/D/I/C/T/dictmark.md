```
// dictMark: в контенте отметить термины словарей концепта (Defs) — нечётко, по первым Deep литерам каждого слова
async function dictMark(root, name) {
const d = await api("/api/dict?name=" + encodeURIComponent(name)).catch(() => null);
if (!d || !d.terms.length) return;
const terms = d.terms.map(t => ({ ...t, ws: wordsOf(t.term) })).filter(t => t.ws.length);
const walk = document.createTreeWalker(root, NodeFilter.SHOW_TEXT, { acceptNode: n => n.parentElement.closest("a, code, pre, .dterm") ? NodeFilter.FILTER_REJECT : NodeFilter.FILTER_ACCEPT });
const nodes = []; while (walk.nextNode()) nodes.push(walk.currentNode);
for (const n of nodes) {
  const parts = n.textContent.split(/([\p{L}\p{N}]+)/u);
  const out = []; let changed = false;
  for (let i = 0; i < parts.length; i++) {
    if (i % 2 === 0) { out.push(parts[i]); continue; }
    const hit = terms.find(t => t.ws.every((w, k) => { const j = i + 2 * k; return j < parts.length && wordEq(parts[j].toLowerCase(), w, d.deep) && (k === 0 || /^[\s\-_]+$/.test(parts[j - 1])); }));
    if (!hit) { out.push(parts[i]); continue; }
    const span = document.createElement("span"); span.className = "dterm"; span.textContent = parts.slice(i, i + 2 * hit.ws.length - 1).join("");
    span.onmouseenter = e => dictTip(e, hit); span.onmouseleave = () => setTimeout(() => { if (!document.querySelector(".dag-tooltip:hover")) document.querySelectorAll(".dag-tooltip").forEach(x => x.remove()); }, 400); out.push(span); i += 2 * hit.ws.length - 2; changed = true; }
  if (changed) n.replaceWith(...out); } }
```
[[Api]] [[Dicttip]] [[Wordeq]] [[Wordsof]]