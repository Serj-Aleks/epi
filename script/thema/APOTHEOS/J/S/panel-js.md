```
// script/infra/panel.js — лента: состояние сервера, предикации и ответы, строка ввода, кнопки шапки
```
{{El}}
{{Scroll}}
{{Addpred}}
{{Addanswer}}
{{Api}}
{{Show}}
{{Act}}
{{Respond}}
{{RunPred}}
{{AskName}}
```
// строка ввода, Enter: ответ trans, clone [ Исходный Новый ], новый концепт (Имя : [], затем nexus), имя темы или предикация
document.getElementById("f").onsubmit = async (e) => {
e.preventDefault();
if (mode === "concept") { conceptDone(inp.value.trim()); return; }
if (mode === "clone") {
  const name = inp.value.trim(); if (!name) return;
  if (!/^\p{Lu}[^\s.:\[\]{}()"]*$/u.test(name)) { note.textContent = "имя концепта — с прописной буквы, без пробелов"; return; }
  mode = null; inp.placeholder = ""; inp.value = ""; note.textContent = "";
  runPred("clone [ " + cloneSrc + " " + name + " ]"); return; }
if (mode === "cnew") {
  const name = inp.value.trim(); if (!name) return;
  if (!/^\p{Lu}[^\s.:\[\]{}()"]*$/u.test(name)) { note.textContent = "имя концепта — с прописной буквы, без пробелов"; return; }
  mode = null; inp.placeholder = ""; inp.value = ""; note.textContent = "";
  const c = await api("/api/card?name=" + encodeURIComponent(name)).catch(() => ({}));
  if (!c.found && !await runPred(name + " : []")) return;
  nxGo(name); return; }
if (mode) {
  const name = inp.value.trim(); if (!name) return;
  const m = mode; inp.value = "";
  if (m === "new") act("/api/thema/new", { name });
  else act("/api/thema/rename", { name: last.theme, to: name });
  return; }
const text = inp.value.trim(); if (!text) return;
inp.value = ""; runPred(text); };
// строка ввода, клавиши: Esc — отмена ввода имени, ↑ ↓ — история
inp.addEventListener("keydown", (e) => {
if (mode === "concept") { if (e.key === "Escape") conceptDone(""); return; }
if (mode) { if (e.key === "Escape") { mode = null; inp.value = ""; inp.placeholder = ""; note.textContent = ""; inp.disabled = !writable; } return; }
if (e.key === "ArrowUp" && hpos > 0) { inp.value = hist[--hpos]; e.preventDefault(); }
if (e.key === "ArrowDown") { hpos = Math.min(hist.length, hpos + 1); inp.value = hist[hpos] || ""; e.preventDefault(); } });
// кнопки шапки и выбор темы, сеанса
document.getElementById("tnew").onclick = () => askName("new");
document.getElementById("tren").onclick = () => askName("rename");
document.getElementById("ticon").onclick = () => themeShow();
{ const si = document.getElementById("sicon"); nxIcon(si, "/api/sdicticon"); si.onclick = () => sdictShow(); }
document.getElementById("cnew").onclick = () => askName("cnew");
tsel.onchange = () => { if (tsel.value) act("/api/thema/open", { name: tsel.value }); };
document.getElementById("new").onclick = () => act("/api/new", {});
document.getElementById("close").onclick = () => act("/api/close", {});
sel.onchange = () => { if (sel.value) act("/api/open", { name: sel.value }); };
// ошибка кода панели — в шапку, чтобы её было видно без консоли
window.addEventListener("error", e => { note.textContent = "ошибка: " + e.message; });
window.addEventListener("unhandledrejection", e => { note.textContent = "ошибка: " + (e.reason && e.reason.message || e.reason); });
// старт: фон дня, состояние сервера
document.body.classList.add(days[new Date().getDay()]);
api("/api/state").then(show);
```
[[Act]] [[Api]] [[AskName]] [[CloneSrc]] [[ConceptDone]] [[Days]] [[Hist]] [[Hpos]] [[Inp]] [[Last]] [[Mode]] [[Note]] [[NxGo]] [[NxIcon]] [[RunPred]] [[SdictShow]] [[Sel]] [[Show]] [[ThemeShow]] [[Tsel]] [[Writable]]
