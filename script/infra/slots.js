// script/infra/slots.js — линза ⊞ слоты: строки концепта с правкой, подбор имени и значения параметра
// lensSlots: ⊞ строки концепта — значение без служебных знаков (show), ✓ собирает запись (value: список Plura — в [ ], слово — строкой) и отправляет «Концепт.Параметр : значение» в строку ввода; пустое — «Концепт.Параметр :», у списка — [] (Rank : — не таксон)
// системный фрейм (sdict) — строки без правки; у связи правится только прямой список, обратный ведёт script; первая строка — имя (rename), вторая — место (Locus), последняя — новый параметр с подбором имени (системные и уже есть в теме); у параметра из Spectr — подбор значения
async function lensSlots(box, c) {
if (c.system) { box.append(el("cbodyline", "системный фрейм sdict — только чтение, правка через репозиторий")); for (const l of c.lines || []) box.append(el("cbodyline", l)); return; }
if (!pvals) pvals = await api("/api/pvalues").catch(() => ({}));
const vals = pvals.values || {}, plura = new Set((pvals.plura || []).map(x => x.toLowerCase())), isList = k => plura.has((k || "").trim().toLowerCase());
for (const [n, vs] of Object.entries(vals)) if (!document.getElementById("pv-" + n)) { const d = document.createElement("datalist"); d.id = "pv-" + n; vs.forEach(x => { const o = document.createElement("option"); o.value = x; d.append(o); }); document.body.append(d); }
// show: значение для правки — без служебных знаков: список без [ ], строка без кавычек
const show = (k, v) => { let m; if (isList(k) && (m = v.match(/^\[\s*([^\[\]]*?)\s*\]$/))) return m[1]; if ((m = v.match(/^"((?:[^"\\]|\\.)*)"$/))) return m[1].replace(/\\(.)/g, (_, x) => x === "n" ? "\n" : x === "t" ? "\t" : x); return v; };
// value: набранное — в запись: у списка — [ … ]; слово со строчной и не терм — строкой; терм с прописной, число, литерал — как есть; начатое с [ ( " { — как набрано
const value = (k, t) => { if (/^[\[("{]/.test(t)) return t; if (isList(k)) return t ? "[ " + t + " ]" : "[]"; if (!t || /^-?\d+(\.\d+)?$/.test(t) || /^@(true|false|none)$/.test(t) || /^\p{Lu}[\p{L}\p{N}_.-]*$/u.test(t)) return t; return '"' + t.replace(/\\/g, "\\\\").replace(/"/g, '\\"') + '"'; };
const send = (k, v) => { k = k.trim(); v = value(k, v.trim()); if (!k) return; inp.value = c.name + "." + k + " :" + (v ? " " + v : ""); document.getElementById("f").requestSubmit(); };
const pvList = key => { const n = Object.keys(vals).find(x => x.toLowerCase() === (key || "").trim().toLowerCase()); return n ? "pv-" + n : ""; };
const row = (key, val, inv) => { const r = el("crow");
  const k = document.createElement(key === null ? "input" : "span"); k.className = "ckey"; if (key === null) { k.placeholder = "Param"; k.spellcheck = false; k.setAttribute("list", "pnames"); } else { k.textContent = key; k.title = key; }
  const pick = key === null || pvList(key), v = document.createElement(pick ? "input" : "textarea"); v.className = "cval"; v.value = key === null ? val : show(key, val); v.spellcheck = false;
  if (pick) { if (key !== null) v.setAttribute("list", pvList(key)); else k.oninput = () => v.setAttribute("list", pvList(k.value)); }
  else { v.rows = 1; const fit = () => { v.style.height = "auto"; v.style.height = v.scrollHeight + "px"; }; v.oninput = () => { v.value = v.value.replace(/\n/g, " "); fit(); }; requestAnimationFrame(fit); }
  const ok = document.createElement("button"); ok.textContent = "✓"; ok.title = "record"; ok.onclick = () => send(key === null ? k.value : key, v.value);
  v.onkeydown = e => { if (e.key === "Enter") { e.preventDefault(); ok.click(); } };
  r.append(k, v, ok); if (inv && inv !== "[]") r.append(el("cinv", "← " + inv)); box.append(r); };
{ const r = el("crow"), k = el("ckey", "Nomen"), v = document.createElement("input"); v.className = "cval"; v.value = c.name; v.spellcheck = false;
  const ok = document.createElement("button"); ok.textContent = "✓"; ok.title = "rename"; ok.onclick = () => { const n = v.value.trim(); if (n && n !== c.name) runPred("rename [ " + c.name + " " + n + " ]"); };
  v.onkeydown = e => { if (e.key === "Enter") ok.click(); }; r.append(k, v, ok); box.append(r); }
if (c.locus) { const r = el("crow"), k = el("ckey", "Locus"), v = document.createElement("input"); v.className = "cval"; v.value = c.locus; v.spellcheck = false;
  const ok = document.createElement("button"); ok.textContent = "✓"; ok.title = "record"; ok.onclick = () => send("Locus", v.value);
  v.onkeydown = e => { if (e.key === "Enter") ok.click(); }; r.append(k, v, ok); box.append(r); }
for (const l of c.lines || []) {
  const m = l.match(/^(\p{Lu}[^\s.]*) :(?: (.*))?$/u); if (m) m[2] = m[2] || "";
  if (!m) { box.append(el("cbodyline", l)); continue; }
  if (linkKeys.includes(m[1]) && m[2].startsWith("[")) { const j = m[2].indexOf("]"); row(m[1], m[2].slice(0, j + 1), m[2].slice(j + 1).trim()); }
  else row(m[1], m[2]); }
row(null, "");
const dl = document.createElement("datalist"), have = new Set((c.lines || []).map(l => l.split(" ")[0].toLowerCase()).concat("locus")); dl.id = "pnames"; box.append(dl);
api("/api/params").then(ps => ps.filter(p => !have.has(p.toLowerCase())).forEach(p => { const o = document.createElement("option"); o.value = p; dl.append(o); })).catch(() => {}); }
