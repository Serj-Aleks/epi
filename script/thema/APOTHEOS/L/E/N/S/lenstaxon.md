```
// lensTaxon: ⬡ таксоны — Taxon концепта; таксон — концепт с Rank
// плашка: картинка, имя, ▾ дочерние, × убрать; поле — подбор, «сделать таксоном» (Rank : 0), «создать таксон»
// каждая правка — предикация Концепт.Taxon : [ … ] в протокол
async function lensTaxon(box, c) {
const all = await api("/api/taxa").catch(() => []), mine = [];
for (const l of c.lines || []) { const m = l.match(/^Taxon : \[([^\]]*)\]/); if (m) mine.push(...m[1].trim().split(/\s+/).filter(Boolean)); }
const save = ns => runPred(c.name + ".Taxon : [ " + ns.join(" ") + " ]");
const pills = el("tpills");
mine.forEach(n => { const t = all.find(x => x.name.toLowerCase() === n.toLowerCase()), p = el("tpill"), ic = el("cicon tpic");
  if (t && t.color) p.style.borderColor = t.color;
  if (t) nxIcon(ic, t.icon);
  const a = document.createElement("a"); a.href = "#"; a.textContent = t ? t.name : n; a.onclick = e => { e.preventDefault(); nxGo(t ? t.name : n); };
  const ex = el("tpx", "▾"); ex.title = "members"; const rm = el("tpx", "×"); rm.title = "remove";
  rm.onclick = () => save(mine.filter(x => x !== n));
  ex.onclick = async () => { const old = p.querySelector(".tplist"); if (old) { old.remove(); return; }
    const ch = await api("/api/children?name=" + encodeURIComponent(t ? t.name : n)).catch(() => []), ls = el("tplist");
    if (!ch.length) ls.append(el("cempty", "—"));
    ch.forEach(x => { const i = document.createElement("a"); i.href = "#"; i.append(el("tpmark", x.taxon ? "⬡" : "▪"), x.name); i.onclick = e => { e.preventDefault(); nxGo(x.name); }; ls.append(i); });
    p.append(ls); };
  p.append(ic, a, ex, rm); pills.append(p); });
const inpT = document.createElement("input"); inpT.className = "cval"; inpT.placeholder = "add taxon..."; inpT.spellcheck = false;
const drop = el("tdrop");
const add = n => save(mine.concat([n]));
inpT.oninput = async () => { drop.innerHTML = ""; const v = inpT.value.trim(), lv = v.toLowerCase(); if (!v) return;
  const used = new Set(mine.map(x => x.toLowerCase()));
  const ms = all.filter(t => t.name.toLowerCase().includes(lv) && !used.has(t.name.toLowerCase())).slice(0, 26);
  ms.forEach(t => { const i = el("titem", t.name); i.onmousedown = e => { e.preventDefault(); add(t.name); }; drop.append(i); });
  if (ms.some(t => t.name.toLowerCase() === lv)) return;
  const ex = await api("/api/card?name=" + encodeURIComponent(v)).catch(() => ({}));
  if (inpT.value.trim() !== v) return;
  if (ex.found) { const i = el("titem tnew", "сделать таксоном «" + ex.name + "»"); i.onmousedown = async e => { e.preventDefault(); if (await runPred(ex.name + ".Rank : 0")) add(ex.name); }; drop.append(i); }
  else if (/^\p{Lu}[^\s.:\[\]{}()"]*$/u.test(v)) { const i = el("titem tnew", "создать таксон «" + v + "»"); i.onmousedown = async e => { e.preventDefault(); if (await runPred(v + " : []") && await runPred(v + ".Rank : 0")) add(v); }; drop.append(i); } };
inpT.onblur = () => setTimeout(() => drop.innerHTML = "", 200);
const wrap = el("twrap"); wrap.append(inpT, drop);
box.append(pills, wrap); }
```
[[Api]] [[El]] [[Nxgo]] [[Nxicon]] [[Runpred]]