```
// addAnswer: ответ в ленту; после nexus (не распознан — нет), clone, rename, union, qwest, qwizt и правки — панель (replay — лента заново, без панели)
function addAnswer(t, turn, replay) {
const a = el("ans" + (turn.error ? " err" : ""));
a.append(el("v", turn.answer));
const f = el("f", (turn.frames || []).join(" ")); f.title = "interpres"; a.append(f);
t.append(a); if (!replay) scroll();
if (replay) return;
if (!turn.error && turn.answer !== "@none" && /^nexus \S+$/.test(turn.pred || "")) cardShow(turn.pred.slice(6));
else if (!turn.error && /^(clone|rename|union)\s/.test(turn.pred || "") && !/^@/.test(turn.answer || "")) cardShow(turn.answer);
else if (!turn.error && /^qwest\s/.test(turn.pred || "")) qwestShow(turn.pred.slice(6).trim().replace(/^"(.*)"$/, "$1"));
else if (!turn.error && /^qwizt\s/.test(turn.pred || "")) qwestShow(turn.pred.slice(6).trim().replace(/^"(.*)"$/, "$1"), false, true);
else if (!turn.error && /^radix\s/.test(turn.pred || "")) qwestShow(turn.pred.slice(6).trim().replace(/^"(.*)"$/, "$1"), false, "r");
else if (!turn.error && cardName) cardShow(cardName); }
```
[[Cardname]] [[Cardshow]] [[El]] [[Qwestshow]] [[Scroll]]