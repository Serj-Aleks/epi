// script/infra/evals.js — линза E: тело активного фрейма и его вычисление в песочнице
// lensCorpus: E тело — роли входа (поле значения, пусто — по умолчанию), строки тела с интерпретацией и итог фрейма под чертой; вычисляется в песочнице только по ↻ и Enter, в файлы не пишется
function lensCorpus(box, c) {
const bar = el("ctools"), go = document.createElement("button"); go.textContent = "↻"; go.title = "вычислить"; bar.append(go); box.append(bar);
const out = el("corpus"); out.append(el("cempty", "↻ — вычислить тело")); box.append(out);
const args = {};
go.onclick = async () => { const q = Object.entries(args).map(([k, v]) => "&a." + encodeURIComponent(k) + "=" + encodeURIComponent(v)).join("");
  const d = await api("/api/corpus?name=" + encodeURIComponent(c.name) + q + (c.system ? "&sys=1" : "")).catch(e => ({ error: e.message })); out.replaceChildren();
  if (d.error) { out.append(el("cempty err", d.error)); return; }
  if (!d.lines || !d.lines.length) { out.append(el("cempty", "тела нет")); return; }
  const t = document.createElement("table"); t.className = "ptab";
  const row = (a, b, bad, cls) => { const tr = document.createElement("tr"), x = document.createElement("td"), y = document.createElement("td"); if (cls) tr.className = cls; const code = document.createElement("code"); code.textContent = a; x.append(code); if (b instanceof Node) y.append(b); else y.textContent = b; if (bad) y.className = "err"; tr.append(x, y); t.append(tr); };
  (d.in || []).forEach(l => { const f = document.createElement("input"); f.className = "cval"; f.spellcheck = false; f.placeholder = l.value; f.value = args[l.text] || ""; f.title = "значение роли " + l.text + " (пусто — по умолчанию), Enter — вычислить";
    f.oninput = () => { args[l.text] = f.value; }; f.onkeydown = e => { if (e.key === "Enter") go.click(); }; row("In " + l.text, f, l.error, "cin"); });
  d.lines.forEach(l => row(l.text, l.value, l.error, l.skip ? "cskip" : ""));
  row(d.name, d.result, d.rerror, "ctotal"); out.append(t); }; }
