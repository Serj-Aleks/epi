```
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
```
[[Api]] [[Cardlinks]] [[Cardrender]] [[Cardset]] [[El]] [[Nxgo]] [[Tabsof]]