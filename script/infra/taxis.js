// script/infra/taxis.js — линзы иерархии Taxon: ⬡ таксоны, ◈ ранг, ↕ вкладки
// tabsOf: дочерние концепта (обратный Taxon) — сначала по I-sort, остальные в алфавите темы; порядок даёт сервер (системный фрейм Dispos)
async function tabsOf(c) {
return api("/api/children?tabs=1&name=" + encodeURIComponent(c.name)).catch(() => []); }
// tabsRender: вкладки — hrznt сверху, vrtcl сбоку; во вкладке контент дочернего и его вкладки
function tabsRender(box, items, mode) {
const wrap = el(mode === "hrznt" ? "tabh" : "tabv"), bar = el("tabbar"), body = el("tabbody");
const show = async (x, b) => { bar.querySelectorAll("button").forEach(y => y.classList.toggle("on", y === b)); body.innerHTML = "";
  const h = await cardRender(x.name, "", []).catch(() => null), cd = el("cbody"); cd.innerHTML = h || ""; cardLinks(cd); body.append(cd);
  const xc = await api("/api/card?name=" + encodeURIComponent(x.name)).catch(() => ({})), xm = cardSet(xc, "Tabs");
  if (xm) { const sub = await tabsOf(xc); if (sub.length) { const nb = el("tabnest"); body.append(nb); tabsRender(nb, sub, xm); } }
  if (!h && !xm) body.append(el("cempty", "—")); };
items.forEach((x, i) => { const b = document.createElement("button"); b.textContent = x.name; b.ondblclick = () => nxGo(x.name); b.title = "двойной щелчок — карточка"; b.onclick = () => show(x, b); bar.append(b); if (!i) show(x, b); });
wrap.append(bar, body); box.append(wrap); }
// lensTabs: ↕ вкладки
async function lensTabs(box, c) {
const items = await tabsOf(c);
if (!items.length) { box.append(el("cempty", "нет дочерних")); return; }
tabsRender(box, items, cardSet(c, "Tabs")); }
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
