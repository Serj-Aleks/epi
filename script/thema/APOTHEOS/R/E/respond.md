```
// respond: ответ сервера — ответы на предикации строки, вопрос trans с выбором словаря или вопрос ✓ ✕
// при выборе темы имя концепта можно поправить (форма слова — синоним); preposit — само слово или препозиция; numer — число
function respond(t, rep) {
if (rep.turns) {
  asking = null;
  rep.turns.forEach((turn, i) => { const tt = i === 0 ? t : addPred(turn.pred); if (i === 0) tt.querySelector(".pred").textContent = turn.pred; addAnswer(tt, turn); });
  if (!rep.turns.length) t.remove();
  inp.disabled = !writable; inp.focus(); return; }
if (rep.options) {
  const q = el("q", rep.question); t.append(q); asking = q; scroll();
  const word = (rep.question.match(/«([^»]+)»/) || [])[1] || "";
  const choose = async (c, label) => {
    q.querySelectorAll("button").forEach(b => b.remove()); q.append(el("f", label));
    mode = null; inp.placeholder = ""; inp.value = ""; inp.disabled = true;
    respond(t, await api("/api/answer", { choice: c })); };
  rep.options.forEach(o => {
    const b = document.createElement("button"); b.textContent = o; q.append(b);
    b.onclick = () => {
      if (o !== last.theme && o !== "numer" && o !== "preposit") { choose(o, o); return; }
      const pre = o === "numer" ? "numer:" : o === "preposit" ? "preposit:" : "thema:";
      mode = "concept"; inp.disabled = false; inp.value = o === "preposit" ? word : o === "numer" ? "" : word.charAt(0).toUpperCase() + word.slice(1);
      inp.placeholder = (o === "numer" ? "число" : o === "preposit" ? "препозиция — сам терм, определение через препозицию — её имя (+), знак определения — тире" : "имя концепта темы " + o) + " (Enter — принять, Esc — пропустить)"; inp.focus();
      conceptDone = (name) => choose(name ? pre + name : "✕", name ? o + ": " + name : "✕"); }; });
  return; }
const q = el("q", rep.question); asking = q;
const yes = document.createElement("button"); yes.textContent = "✓"; yes.title = "yes (y)";
const no = document.createElement("button"); no.textContent = "✕"; no.title = "no (n)";
q.append(yes, no); t.append(q); scroll(); yes.focus();
const answer = async (v) => { document.removeEventListener("keydown", key); yes.remove(); no.remove(); q.append(el("f", v ? "✓" : "✕")); respond(t, await api("/api/answer", { answer: v })); };
const key = (e) => { if (e.key === "y") answer(true); if (e.key === "n") answer(false); };
yes.onclick = () => answer(true); no.onclick = () => answer(false);
document.addEventListener("keydown", key); }
```
[[Addanswer]] [[Addpred]] [[Api]] [[Asking]] [[Conceptdone]] [[El]] [[Inp]] [[Last]] [[Mode]] [[Scroll]] [[Writable]]