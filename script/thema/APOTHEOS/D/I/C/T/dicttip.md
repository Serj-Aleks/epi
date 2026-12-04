```
// dictTip: подсказка термина — определение и словарь (переход)
function dictTip(e, t) {
document.querySelectorAll(".dag-tooltip").forEach(x => x.remove());
const tip = el("dag-tooltip"); tip.append(el("dag-tooltip-title", t.term), el("dtdef", t.def));
const a = document.createElement("a"); a.href = "#"; a.className = "dtdict"; a.textContent = "↗ " + t.dict; a.onclick = ev => { ev.preventDefault(); nxGo(t.dict); }; tip.append(a);
tip.style.left = Math.min(e.clientX + 12, innerWidth - 300) + "px"; tip.style.top = (e.clientY + 14) + "px"; tip.style.maxWidth = "280px";
tip.onmouseleave = () => tip.remove(); document.body.append(tip); }
```
[[El]] [[Nxgo]]