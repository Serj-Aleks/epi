```
// sdictOpen: системные фреймы с фильтром — только чтение; ↻ — sdict из репозитория (проверка Sdir, иначе прежний), ответ — в строке сообщений
async function sdictOpen() {
const sd = await api("/api/sdict").catch(() => []);
if (qwestKey !== "\u0000s") return;
cardBox.hidden = false; cardBox.innerHTML = ""; cardBox.scrollTop = 0; cardBox.dataset.name = ""; cardCss("");
const st = pstack[pstack.length - 1] || {}, head = el("chead"), ic = el("cicon"); nxIcon(ic, "/api/sdicticon");
head.append(pBackBtn(), ic, el("cname", "sdict"));
const tools = el("ctools"), up = document.createElement("button"), x = document.createElement("button");
up.textContent = "↻"; up.title = "обновить sdict из репозитория"; up.onclick = async () => { up.disabled = true; note.textContent = "sdict: загрузка…";
  try { const r = await api("/api/sdict/update", {}); note.textContent = "sdict обновлён: фреймов " + r.frames; sdictOpen(); } catch (e) { note.textContent = "sdict: " + e.message; up.disabled = false; } };
x.textContent = "✕"; x.title = "close"; x.onclick = cardHide; tools.append(up, x); head.append(tools); cardBox.append(head);
const fh = el("thfilter"), flt = document.createElement("input"); flt.className = "cval"; flt.placeholder = "filter"; flt.spellcheck = false;
fh.append(flt, el("thmeta", String(sd.length))); cardBox.append(fh);
const list = el("clens qlist"); cardBox.append(list);
const draw = () => { list.innerHTML = ""; const fs = flt.value.toLowerCase().split("&").map(t => t.trim()).filter(Boolean);
  const shown = sd.filter(r => fs.every(f => r.name.toLowerCase().includes(f)));
  if (!shown.length) { list.append(el("cempty", "—")); return; }
  shown.forEach(r => { const row = el("qrow"), ic2 = el("cicon"); nxIcon(ic2, r.icon);
    const a = document.createElement("a"); a.href = "#"; a.className = "qname"; a.title = qinfo(r); a.innerHTML = mark(r.name, fs); a.onclick = e => { e.preventDefault(); cardShow(r.name, false, true); };
    const top = el("qtop"); top.append(ic2, a); row.append(top); list.append(row); }); };
flt.value = st.f || ""; flt.oninput = () => { st.f = flt.value; draw(); }; draw(); }
```
[[Api]] [[CardBox]] [[CardCss]] [[CardHide]] [[CardShow]] [[El]] [[Mark]] [[Note]] [[NxIcon]] [[PBackBtn]] [[Pstack]] [[Qinfo]] [[QwestKey]]