```
// runPred: предикация в протокол, как ввод в строке; true — выполнена, без сеанса — подсказка; вопрос ждёт ответа — показать его
async function runPred(text) {
if (asking) { asking.scrollIntoView({ block: "center" }); const b = asking.querySelector("button"); if (b) b.focus(); note.textContent = "сначала ответьте на вопрос в ленте"; return false; }
if (!writable) { note.textContent = "сеанс закрыт — откройте сеанс ＋"; inp.value = text; return false; }
hist.push(text); hpos = hist.length; inp.disabled = true;
const t = addPred(text);
try { respond(t, await api("/api/eval", { text })); return true; }
catch (err) { addAnswer(t, { answer: String(err.message), error: true }); inp.disabled = !writable; inp.focus(); return false; } }
```
[[Addanswer]] [[Addpred]] [[Api]] [[Asking]] [[Hist]] [[Hpos]] [[Inp]] [[Note]] [[Respond]] [[Writable]]