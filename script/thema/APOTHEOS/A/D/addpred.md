```
// addPred: предикация в ленту (replay — лента заново, прокрутка одна в конце)
function addPred(text, replay) { const t = el("turn"); t.append(el("pred", text)); log.append(t); if (!replay) scroll(); return t; }
```
[[El]] [[Log]] [[Scroll]]