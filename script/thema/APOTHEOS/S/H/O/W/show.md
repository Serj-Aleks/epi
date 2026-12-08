```
// show: состояние сервера — темы, сеансы, лента текущего сеанса; другая тема или сеанс закрывает панель, без панели — карточка последнего nexus
function show(st) {
if (!last || last.theme !== st.theme || last.current !== st.current) cardHide();
last = st; mode = null; inp.placeholder = "";
note.textContent = "";
tsel.innerHTML = "";
if (!st.theme) { const o = document.createElement("option"); o.textContent = "—"; o.value = ""; tsel.append(o); }
for (const t of st.themes || []) { const o = document.createElement("option"); o.value = o.textContent = t; o.selected = t === st.theme; tsel.append(o); }
{ const d = st.dies || {}; dies.textContent = (d.g || []).join(" · "); dies.title = d.err || "день года · день от " + d.nuld; dies.classList.toggle("err", !!d.err); if (d.err) dies.textContent = "Nuld?"; }
document.getElementById("tren").disabled = !st.theme;
{ const ti = document.getElementById("ticon"); ti.innerHTML = ""; ti.disabled = !st.theme; if (st.theme) nxIcon(ti, "/api/themeicon?name=" + encodeURIComponent(st.theme)); if (!cardName) favicon(""); }
document.getElementById("cnew").disabled = !st.theme || !st.current || st.closed;
document.getElementById("new").disabled = !st.theme;
if (!st.theme) note.textContent = "создайте тему ＋";
sel.innerHTML = "";
if (!st.current) { const o = document.createElement("option"); o.textContent = "—"; o.value = ""; sel.append(o); }
for (const s of st.seanses || []) { const o = document.createElement("option"); o.value = s.name; o.textContent = s.name.replace(/^seans-/, "").replace(/\.epi$/, "") + (s.closed ? " ■" : ""); o.selected = s.name === st.current; sel.append(o); }
writable = !!st.current && !st.closed;
document.getElementById("close").disabled = !writable;
log.innerHTML = ""; hist = []; asking = null;
for (const turn of st.turns || []) { const t = addPred(turn.pred, true); addAnswer(t, turn, true); hist.push(turn.pred); }
if (cardBox.hidden) { const n = (st.turns || []).filter(t => !t.error && t.answer !== "@none" && /^nexus \S+$/.test(t.pred)).pop(); if (n) cardShow(n.pred.slice(6)); }
scroll(); hpos = hist.length;
inp.disabled = !writable;
if (st.pending && st.pending.question) { inp.disabled = true; respond(addPred(st.pending.pred), { question: st.pending.question, options: st.pending.options }); }
else if (writable) inp.focus(); }
```
[[Addanswer]] [[Addpred]] [[Asking]] [[CardBox]] [[CardHide]] [[CardName]] [[CardShow]] [[Dies]] [[Favicon]] [[Hist]] [[Hpos]] [[Inp]] [[Last]] [[Log]] [[Mode]] [[Note]] [[NxIcon]] [[Respond]] [[Scroll]] [[Sel]] [[Tsel]] [[Writable]]
