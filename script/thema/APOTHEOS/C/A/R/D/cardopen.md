```
// cardOpen: собрать карточку отдельно и поставить целиком (правки подряд не дублируют линзы); имя сверяется без учёта регистра (NewSeans — карточка Newseans)
// та же карточка после правки — на месте, новая — с начала; цвет концепта — в шапке, картинка — во вкладке
// концепта нет — сообщение, панель остаётся с прежней карточкой; // кнопки линз ◈, ↕, ⊛, E — только при Rank > 0, Tabs, Process, теле Corpus; системный фрейм (sdict) — без ⬡ и ⧉, имя с подсказкой «правка через репозиторий»
async function cardOpen(name) {
const gen = ++cardGen, root = document.createElement("div");
let c;
try { c = await api("/api/card?name=" + encodeURIComponent(name) + (cardSys ? "&sys=1" : "")); } catch (e) { note.textContent = "ошибка: " + e.message; return; }
if (!c.found) { note.textContent = "нет концепта " + name; if (cardName === name) cardName = cardBox.hidden ? null : cardBox.dataset.name || null; const t = pstack[pstack.length - 1]; if (t && t.k === "c" && t.a === name) pstack.pop(); return; }
if (!cardName || name.toLowerCase() !== cardName.toLowerCase()) return;
cardName = c.name;
const keep = cardBox.dataset.name === c.name ? cardBox.scrollTop : 0; cardBox.dataset.name = c.name;
const head = el("chead"), ic = el("cicon"); nxIcon(ic, c.icon);
head.append(pBackBtn(), ic, el("cname", c.name)); if (c.system) head.querySelector(".cname").title = "системный фрейм (sdict) — правка через репозиторий";
if (c.color) { head.style.borderBottom = "3px solid " + c.color; head.querySelector(".cname").style.color = c.color; }
favicon(c.icon);
const tools = el("ctools");
[["graph", "✦"], ["taxon", "⬡"], ["content", "≡"], ["process", "⊛"], ["rank", "◈"], ["tabs", "↕"], ["corpus", "E"], ["slots", "⊞"]].filter(([k]) => (k !== "taxon" || !c.system) && (k !== "rank" || cardRank(c) > 0) && (k !== "tabs" || cardSet(c, "Tabs")) && (k !== "process" || cardSet(c, "Process")) && (k !== "corpus" || c.corpus)).forEach(([k, g]) => { const b = document.createElement("button"); b.textContent = g; b.title = k; b.className = lens[k] ? "on" : ""; b.onclick = () => { lens[k] = !lens[k]; cardName = c.name; cardOpen(c.name); }; tools.append(b); });
const cl = document.createElement("button"); cl.textContent = "⧉"; cl.title = "clone"; cl.onclick = () => { cloneSrc = c.name; askName("clone"); }; if (!c.system) tools.prepend(cl);
const x = document.createElement("button"); x.textContent = "✕"; x.title = "close"; x.onclick = cardHide; tools.append(x);
const fi = document.createElement("input"); fi.className = "cval cfind"; fi.placeholder = "find"; fi.spellcheck = false; fi.title = "поиск внутри концепта и его синонимов (md, html, json, xml, txt)";
const mine = cardFind && cardFind.name.toLowerCase() === c.name.toLowerCase(); if (mine) fi.value = cardFind.q;
const fbox = el("clens flist"); fbox.hidden = true;
fi.onkeydown = e => { if (e.key === "Enter") findRun(fbox, c, fi.value.trim()); if (e.key === "Escape") { fi.value = ""; cardFind = null; cardOpen(c.name); } };
head.append(fi, tools); root.append(head, fbox);
if (c.errors) { const eb = el("cerr"); eb.title = "ошибки последней сборки epic"; c.errors.forEach(t => eb.append(el("cerrl", t))); root.append(eb); }
if (mine && cardFind.q) findRun(fbox, c, cardFind.q);
const sq = c.system ? "&sys=1" : "";
const css = c.sats.includes("css") ? (await api("/api/sat?name=" + encodeURIComponent(c.name) + "&ext=css" + sq).catch(() => ({}))).text : "";
if (lens.graph) { const d = await api("/api/nexus?name=" + encodeURIComponent(name) + sq).catch(() => null);
  if (d && d.found) { const sides = ["nw", "ne", "wt", "et", "sw", "se", "nr", "st"];
    const hide = new Set((d.graph || []).map(s => s.toLowerCase()));
    const sd = Object.assign({}, d); sides.forEach(s => { if (hide.has(s)) sd[s] = []; });
    const box = el("clens"); nxSvg(box, sd); box.append(Object.assign(document.createElement("hr"), { className: "dag-divider" })); nxList(box, d); root.append(box); } }
if (lens.taxon) { const box = el("clens tlens"); root.append(box); await lensTaxon(box, c); }
if (lens.content) { const box = el("clens"); root.append(box); await lensContent(box, c); }
if (lens.process && cardSet(c, "Process")) { const box = el("clens"); root.append(box); await lensProcess(box, c); }
if (lens.rank && cardRank(c) > 0) { const box = el("clens"); root.append(box); await lensRank(box, c); }
if (lens.tabs && cardSet(c, "Tabs")) { const box = el("clens"); root.append(box); await lensTabs(box, c); }
if (lens.corpus && c.corpus) { const box = el("clens"); lensCorpus(box, c); root.append(box); }
if (lens.slots) { const box = el("clens"); lensSlots(box, c); root.append(box); }
if (gen !== cardGen) return;
cardCss(css); cardBox.hidden = false; cardBox.replaceChildren(...root.childNodes); cardBox.scrollTop = keep; }
```
[[Api]] [[AskName]] [[CardBox]] [[CardCss]] [[CardFind]] [[CardGen]] [[CardHide]] [[CardName]] [[CardRank]] [[CardSet]] [[CardSys]] [[CloneSrc]] [[El]] [[Favicon]] [[FindRun]] [[Lens]] [[LensContent]] [[LensCorpus]] [[LensProcess]] [[LensRank]] [[LensSlots]] [[LensTabs]] [[LensTaxon]] [[Note]] [[NxIcon]] [[NxList]] [[NxSvg]] [[PBackBtn]] [[Pstack]]