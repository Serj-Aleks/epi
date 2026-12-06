```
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
```
[[Api]] [[CardOpen]] [[El]] [[Note]] [[NxGo]] [[NxTip]] [[Show]]
