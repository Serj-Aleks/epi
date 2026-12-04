```
// themeOpen: сверху текущая тема, щелчок по иконке в шапке — все темы (щелчок по теме — переключить); ниже концепты текущей темы с фильтром (⬡ — таксон, ▪ — концепт)
async function themeOpen() {
const ts = await api("/api/themes").catch(() => []), rs = last && last.theme ? await api("/api/qwest?q=").catch(() => []) : [];
if (qwestKey !== "\u0000t") return;
cardBox.hidden = false; cardBox.innerHTML = ""; cardBox.scrollTop = 0; cardBox.dataset.name = ""; cardCss("");
const st = pstack[pstack.length - 1] || {}, head = el("chead"), ic = el("cicon"), cur = ts.find(t => t.name === (last && last.theme));
if (cur) nxIcon(ic, cur.icon);
ic.title = st.all ? "текущая тема" : "все темы"; ic.onclick = () => { st.all = !st.all; themeOpen(); };
head.append(pBackBtn(), ic, el("cname", (last && last.theme) || "—"));
const tools = el("ctools"), x = document.createElement("button"); x.textContent = "✕"; x.title = "close"; x.onclick = cardHide; tools.append(x); head.append(tools); cardBox.append(head);
const tl = el("clens thlist");
ts.filter(t => st.all || t.name === (last && last.theme)).forEach(t => { const row = el("throw" + (t.name === (last && last.theme) ? " on" : "")), ti = el("cicon"); nxIcon(ti, t.icon);
  const a = document.createElement("a"); a.href = "#"; a.className = "qname"; a.textContent = t.name; a.onclick = async e => { e.preventDefault(); if (t.name !== last.theme) { await act("/api/thema/open", { name: t.name }); themeShow(); } };
  row.append(ti, a, el("thmeta", `концептов ${t.concepts} · таксонов ${t.taxa} · спутников ${t.sats} · сеансов ${t.seans}` + (t.last ? ` · последний ${t.last}` : ""))); tl.append(row); });cardBox.append(tl);
const fh = el("thfilter"), flt = document.createElement("input"); flt.className = "cval"; flt.placeholder = "filter"; flt.spellcheck = false;
const qa = document.createElement("button"); qa.textContent = "∀"; qa.title = "qwizt"; qa.onclick = () => { const v = flt.value.trim(); if (v) runPred("qwizt \"" + v.replace(/"/g, "") + "\""); };
fh.append(flt, qa, el("thmeta", String(rs.length))); cardBox.append(fh);
const list = el("clens qlist"); cardBox.append(list);
const draw = () => { list.innerHTML = ""; const fs = flt.value.toLowerCase().split("&").map(t => t.trim()).filter(Boolean);
  const shown = rs.filter(r => fs.every(f => r.name.toLowerCase().includes(f)));
  if (!shown.length) { list.append(el("cempty", "—")); return; }
  shown.forEach(r => { const row = el("qrow"), ic2 = el("cicon"); nxIcon(ic2, r.icon);
    const a = document.createElement("a"); a.href = "#"; a.className = "qname"; a.title = qinfo(r); a.innerHTML = mark(r.name, fs); a.onclick = e => { e.preventDefault(); nxGo(r.name); };
    const top = el("qtop"), mk = el("tpmark", r.taxon ? "⬡" : "▪"); top.append(mk, ic2, a); row.append(top); list.append(row); }); };
flt.value = st.f || ""; flt.oninput = () => { st.f = flt.value; draw(); }; draw(); }
```
[[Act]] [[Api]] [[Cardbox]] [[Cardcss]] [[Cardhide]] [[El]] [[Last]] [[Mark]] [[Nxgo]] [[Nxicon]] [[Pbackbtn]] [[Pstack]] [[Qinfo]] [[Qwestkey]] [[Runpred]] [[Themeshow]]