// script/infra/lense.js — линзы карточки: ≡ контент со словарями, ⊛ процесс (⬡ ◈ ↕ — taxis.js, ⊞ — slots.js, E — evals.js)
// lensContent: ≡ контент — спутник Content или md, найденное внутри концепта подсвечено; ✎ — редактор спутников
async function lensContent(box, c) {
const bar = el("cbar"), body = el("cbody");
const view = async () => { bar.innerHTML = ""; const b = document.createElement("button"); b.textContent = "✎"; b.title = "redaction"; b.onclick = edit; if (!c.system) bar.append(b);
  const f = cardFind && cardFind.name.toLowerCase() === c.name.toLowerCase() ? cardFind : null;
  const h = await cardRender(c.name, f && f.ext || c.content, [], c.system).catch(() => null); body.innerHTML = h ? h : '<div class="cempty">—</div>'; cardLinks(body); await dictMark(body, c.name); if (f) findMark(body, f.q); };
const edit = async () => { bar.innerHTML = "";
  const s = document.createElement("select"); (last.satTypes || []).forEach(t => { const o = document.createElement("option"); o.value = o.textContent = t + (c.sats.includes(t) ? "" : " ·"); o.value = t; o.selected = t === c.content; s.append(o); });
  const ok = document.createElement("button"); ok.textContent = "✓"; ok.title = "record";
  const no = document.createElement("button"); no.textContent = "✕"; no.title = "cancel"; no.onclick = view;
  bar.append(s, ok, no);
  const ta = document.createElement("textarea"); ta.className = "cedit"; ta.spellcheck = false; body.innerHTML = ""; body.append(ta);
  const load = async () => { ta.value = (await api("/api/sat?name=" + encodeURIComponent(c.name) + "&ext=" + s.value + (c.system ? "&sys=1" : ""))).text || ""; };
  s.onchange = load; await load();
  ok.onclick = async () => { try { Object.assign(c, await api("/api/sat", { name: c.name, ext: s.value, text: ta.value })); } catch (e) { note.textContent = e.message; return; } cardOpen(c.name); api("/api/state").then(show); }; };
box.append(bar, body); await view(); }
// wordsOf: слова строки в нижнем регистре
function wordsOf(s) { return s.toLowerCase().split(/[\s\-_]+/).filter(Boolean); }
// wordEq: слова равны по первым d литерам, слово короче d — точно
function wordEq(a, b, d) { return a.length < d || b.length < d ? a === b : a.slice(0, d) === b.slice(0, d); }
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
// dictTip: подсказка термина — определение и словарь (переход)
function dictTip(e, t) {
document.querySelectorAll(".dag-tooltip").forEach(x => x.remove());
const tip = el("dag-tooltip"); tip.append(el("dag-tooltip-title", t.term), el("dtdef", t.def));
const a = document.createElement("a"); a.href = "#"; a.className = "dtdict"; a.textContent = "↗ " + t.dict; a.onclick = ev => { ev.preventDefault(); nxGo(t.dict); }; tip.append(a);
tip.style.left = Math.min(e.clientX + 12, innerWidth - 300) + "px"; tip.style.top = (e.clientY + 14) + "px"; tip.style.maxWidth = "280px";
tip.onmouseleave = () => tip.remove(); document.body.append(tip); }
// lensProcess: ⊛ процесс — ситуации: объект, препозиция, объект; ▶ — синонимы
// последняя строка — новая ситуация со следующим номером в теме
async function lensProcess(box, c) {
const rows = await api("/api/process?name=" + encodeURIComponent(c.name)).catch(() => []);
if (!rows.length) box.append(el("cempty", "нет ситуаций"));
const t = document.createElement("table"); t.className = "ptab";
t.innerHTML = "<tr><th>№</th><th>объект</th><th>препозиция</th><th>объект</th></tr>";
const cell = x => { const td = document.createElement("td");
  if (x.exists) { const a = document.createElement("a"); a.href = "#"; a.textContent = x.name; a.onclick = e => { e.preventDefault(); nxGo(x.name); }; td.append(a); } else td.append(x.name);
  if (x.alias && x.alias.length) { const tr = document.createElement("span"); tr.className = "ptrig"; tr.textContent = "▶"; tr.onclick = e => nxTip(e, { name: x.name, neighbors: x.alias.map(n => ({ name: n })) }, x.name); td.append(" ", tr); }
  return td; };
rows.forEach(r => { const tr = document.createElement("tr"), n = document.createElement("td"); n.className = "pnum"; n.textContent = r.key; tr.append(n, cell(r.a), cell(r.p), cell(r.b)); t.append(tr); });
const add = document.createElement("tr"), ins = [0, 1, 2].map(i => { const td = document.createElement("td"), v = document.createElement("input"); v.className = "cval"; v.placeholder = ["объект", "препозиция", "объект"][i]; v.spellcheck = false; td.append(v); add.append(td); return v; });
const okd = document.createElement("td"), ok = document.createElement("button"); ok.textContent = "✓"; ok.title = "добавить ситуацию"; okd.append(ok); add.prepend(okd);
ok.onclick = async () => { const s = ins.map(v => v.value.trim()); if (s.some(x => !x)) return; try { await api("/api/situation", { name: c.name, text: s.join(" ") }); } catch (e) { note.textContent = e.message; return; } cardOpen(c.name); api("/api/state").then(show); };
ins.forEach(v => v.onkeydown = e => { if (e.key === "Enter") ok.click(); }); t.append(add);
const w = el("pwrap"); w.append(t); box.append(w); }
