```
// nxList: список связей под графом; List : [ … ] — скрытые связи; у корня — диалекты: концепты корня и его синонимов по темам
function nxList(box, data) {
const skip = new Set((data.list || []).map(s => s.toLowerCase()));
const code = t => (data.codes || {})[t] || t, center = data.center.name;
const secs = [["NW", "nw", "nwType", "nw"], ["NE", "ne", "nwType", "nw"], ["WT", "wt", "wtType", "wt"], ["ET", "et", "wtType", "wt"],
  ["SW", "sw", "swType", "sw"], ["SE", "se", "swType", "sw"], ["NR", "nr", "nrType", "nr"], ["ST", "st", "nrType", "nr"]]
  .map(([l, s, t, c]) => ({ label: l + "-" + code(data[t]), nodes: data[s], cls: "dag-section-" + c, key: data[t] }))
  .concat((data.extra || []).flatMap(x => [{ label: "DX-" + code(x.type), nodes: x.direct, cls: "dag-section-extra", key: x.type }, { label: "IX-" + code(x.type), nodes: x.inverse, cls: "dag-section-extra", key: x.type }]))
  .filter(s => !skip.has((s.key || "").toLowerCase()));
const root = el("dag-list");
const link = (n, sec) => { const a = document.createElement("a"); a.href = "#"; a.textContent = n.name; a.className = sec ? "dag-link dag-link-secondary" : "dag-link"; a.onclick = e => { e.preventDefault(); nodeGo(n); }; return a; };
secs.forEach(sec => { if (!sec.nodes || !sec.nodes.length) return;
  const div = el("dag-section " + sec.cls), lab = document.createElement("span"); lab.className = "dag-section-label"; lab.textContent = sec.label + ": "; div.append(lab);
  sec.nodes.forEach((n, i) => { if (i) div.append(" "); div.append(link(n));
    const clean = nxVisible(n, center);
    if (clean.length) { div.append(" [ "); clean.forEach((nb, k) => { if (k) { const s = document.createElement("span"); s.className = "dag-link-sep"; s.textContent = " · "; div.append(s); } div.append(link(nb, true)); }); div.append(" ]"); } });
  root.append(div); });
(data.dialects || []).forEach(d => { if (!d.concepts || !d.concepts.length) return;
  const div = el("dag-section dag-section-extra"), lab = document.createElement("span"); lab.className = "dag-section-label"; lab.textContent = d.root + ": "; div.append(lab);
  d.concepts.forEach((w, i) => { if (i) { const s = document.createElement("span"); s.className = "dag-link-sep"; s.textContent = " · "; div.append(s); }
    if (w.theme) { const t = document.createElement("span"); t.className = "dag-link-secondary"; t.textContent = w.theme + " "; div.append(t); } div.append(link(w)); });
  root.append(div); });
box.append(root); }
```
[[El]] [[Nodego]] [[Nxvisible]]