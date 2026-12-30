```
// cardRender: контент концепта с трансклюзиями, без повторов по кругу; sys — системного фрейма; md в html — на сервере (системный фрейм Typog, блоки кода в нём — без {{ }}); svg — без пролога и DOCTYPE
async function cardRender(name, ext, seen, sys) {
const c = await api("/api/card?name=" + encodeURIComponent(name) + (sys ? "&sys=1" : ""));
if (!c.found) return null;
ext = ext || c.content;
const sat = await api("/api/sat?name=" + encodeURIComponent(name) + "&ext=" + ext + (ext === "md" ? "&html=1" : "") + (sys ? "&sys=1" : ""));
const raw = sat.text || "";
if (!raw.trim()) return "";
const inc = [], vis = new Set(seen).add(c.name.toLowerCase());
const hold = s => s.replace(/\{\{([^{}]+)\}\}/g, (_, n) => { inc.push(n.trim()); return `\x00I${inc.length - 1}\x00`; });
const marked = () => raw.split(/(^```[^\n]*\n[\s\S]*?^```[ \t]*$)/m).map((p, i) => i % 2 ? p : hold(p)).join("");
const html = ext === "md" ? hold(sat.html || "") : ext === "html" ? refLinks(marked()) : ext === "svg" ? (s => s.slice(Math.max(0, s.indexOf("<svg"))))(marked()) : "<pre>" + esc(marked()) + "</pre>";
const parts = await Promise.all(inc.map(n => vis.has(n.toLowerCase()) ? null : cardRender(n, "", vis).catch(() => null)));
return html.replace(/\x00I(\d+)\x00/g, (_, i) => parts[i] == null ? esc("{{" + inc[i] + "}}") : `<div class="cinc" title="${esc(inc[i])}">${parts[i]}</div>`); }
```
[[Api]] [[Esc]] [[RefLinks]]