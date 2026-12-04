```
// nxTip: подсказка узла — имя и соседи, щелчок — переход
function nxTip(evt, n, center) {
evt.stopPropagation(); document.querySelectorAll(".dag-tooltip").forEach(e => e.remove());
const tip = el("dag-tooltip"), h = document.createElement("a"); h.href = "#"; h.textContent = n.name; h.className = "dag-tooltip-title";
h.onclick = e => { e.preventDefault(); nodeGo(n); }; tip.append(h);
const clean = nxVisible(n, center);
if (clean.length) { const ul = document.createElement("ul"); ul.className = "dag-tooltip-list";
  clean.forEach(x => { const li = document.createElement("li"), a = document.createElement("a"); a.href = "#"; a.textContent = x.name; a.onclick = e => { e.preventDefault(); nodeGo(x); }; li.append(a); ul.append(li); });
  tip.append(ul); }
tip.style.left = Math.min(evt.clientX + 12, innerWidth - 230) + "px"; tip.style.top = evt.clientY + "px";
document.body.append(tip); }
```
[[El]] [[Nodego]] [[Nxvisible]]