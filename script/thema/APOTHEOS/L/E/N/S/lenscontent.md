```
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
```
[[Api]] [[CardFind]] [[CardLinks]] [[CardOpen]] [[CardRender]] [[DictMark]] [[El]] [[FindMark]] [[Last]] [[Note]] [[Show]]
