```
// lensRank: ◈ ранг — дерево дочерних на глубину Rank; ▶ раскрыть, ⬡ таксон, ▪ концепт
async function lensRank(box, c) {
const max = cardRank(c), tree = el("rtree");
const node = (x, depth) => { const n = el("rnode"), row = el("rrow"), ar = el("rarrow", depth < max ? "▶" : " ");
  const a = document.createElement("a"); a.href = "#"; a.className = "rlink"; a.textContent = x.name; a.onclick = e => { e.preventDefault(); nxGo(x.name); };
  row.append(ar, el("tpmark", x.taxon ? "⬡" : "▪"), a); n.append(row);
  if (depth < max) { const kids = el("rkids"); kids.hidden = true; n.append(kids); ar.classList.add("on");
    ar.onclick = async () => { if (kids.hidden && !kids.dataset.loaded) { kids.dataset.loaded = "1"; const ch = await api("/api/children?name=" + encodeURIComponent(x.name)).catch(() => []);
        if (!ch.length) kids.append(el("cempty", "—")); ch.forEach(y => kids.append(node(y, depth + 1))); }
      kids.hidden = !kids.hidden; ar.textContent = kids.hidden ? "▶" : "▼"; }; }
  return n; };
const ch = await api("/api/children?name=" + encodeURIComponent(c.name)).catch(() => []);
if (!ch.length) tree.append(el("cempty", "нет дочерних")); ch.forEach(x => tree.append(node(x, 1)));
box.append(tree); }
```
[[Api]] [[Cardrank]] [[El]] [[Nxgo]]