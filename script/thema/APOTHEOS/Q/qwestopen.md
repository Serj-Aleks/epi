```
// qwestOpen: список qwest с фильтром по имени (& — и), ⬡ — таксон, ▪ — концепт; концепт другой темы переключает тему; radix — корни и число их концептов
async function qwestOpen(qs, all) {
let rs;
const rad = all === "r";
try { rs = await api((rad ? "/api/radix?q=" : all ? "/api/qwizt?q=" : "/api/qwest?q=") + encodeURIComponent(qs)); } catch (e) { return; }
if ((rad ? "\u0002" : all ? "\u0001" : "") + qs !== qwestKey) return;
rs = rs || []; cardBox.hidden = false; cardBox.innerHTML = ""; cardBox.scrollTop = 0; cardBox.dataset.name = ""; cardCss("");
const ts = qs.toLowerCase().split("&").map(t => t.trim()).filter(Boolean);
const head = el("chead"), st = pstack[pstack.length - 1] || {}; head.append(pBackBtn(), el("cname", (rad ? "radix " : all ? "qwizt " : "qwest ") + (qs ? "«" + qs + "»" : "—") + " · " + rs.length));
const flt = document.createElement("input"); flt.className = "cval"; flt.placeholder = "filter"; flt.spellcheck = false;
const tools = el("ctools"), x = document.createElement("button"); x.textContent = "✕"; x.title = "close"; x.onclick = cardHide; tools.append(x);
head.append(flt, tools); cardBox.append(head);
const list = el("clens qlist"); cardBox.append(list);
const draw = () => { list.innerHTML = ""; const fs = flt.value.toLowerCase().split("&").map(t => t.trim()).filter(Boolean);
  const shown = rs.filter(r => fs.every(f => r.name.toLowerCase().includes(f)));
  if (!shown.length) { list.append(el("cempty", "—")); return; }
  shown.forEach(r => { const row = el("qrow"), ic = el("cicon"); nxIcon(ic, r.icon);
    const a = document.createElement("a"); a.href = "#"; a.className = "qname"; a.title = qinfo(r); a.innerHTML = mark(r.name, ts.concat(fs)); a.onclick = async e => { e.preventDefault(); if (all && !rad && r.theme !== last.theme) await act("/api/thema/open", { name: r.theme }); nxGo(r.name); };
    const top = el("qtop"), mk = el("tpmark", r.taxon ? "⬡" : "▪"); top.append(mk, ic, a); if (r.type || all) top.append(el("qtype", (all && !rad ? r.theme + (r.type ? " · " : "") : "") + (r.type || ""))); row.append(top);
    if (r.excerpt) { const ex = el("qex"); ex.innerHTML = mark(r.excerpt, ts); row.append(ex); }
    list.append(row); }); };
flt.value = st.f || ""; flt.oninput = () => { st.f = flt.value; draw(); }; draw(); }
```
[[Act]] [[Api]] [[Cardbox]] [[Cardcss]] [[Cardhide]] [[El]] [[Last]] [[Mark]] [[Nxgo]] [[Nxicon]] [[Pbackbtn]] [[Pstack]] [[Qinfo]] [[Qwestkey]]