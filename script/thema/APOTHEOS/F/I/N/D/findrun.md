```
// findRun: поиск внутри концепта — концепт и синонимы, тип спутника, отрывок
// щелчок — концепт, его спутник в линзе контента, найденное подсвечено
async function findRun(box, c, q) {
box.innerHTML = ""; box.hidden = !q; if (!q) return;
const rs = await api("/api/find?name=" + encodeURIComponent(c.name) + "&q=" + encodeURIComponent(q)).catch(() => []), ts = q.toLowerCase().split("&").map(t => t.trim()).filter(Boolean);
if (!rs.length) { box.append(el("cempty", "не найдено")); return; }
rs.forEach(r => { const row = el("qrow"), a = document.createElement("a"); a.href = "#"; a.className = "qname"; a.innerHTML = mark(r.name, ts);
  a.onclick = e => { e.preventDefault(); cardFind = { name: r.name, ext: r.type, q }; lens.content = true; r.name.toLowerCase() === c.name.toLowerCase() ? cardOpen(c.name) : nxGo(r.name); };
  const top = el("qtop"); top.append(a, el("qtype", r.type || "Nomen")); row.append(top);
  if (r.excerpt) { const ex = el("qex"); ex.innerHTML = mark(r.excerpt, ts); row.append(ex); }
  box.append(row); }); }
```
[[Api]] [[Cardfind]] [[Cardopen]] [[El]] [[Lens]] [[Mark]] [[Nxgo]]