```
// findMark: подсветить слова запроса в тексте линзы и прокрутить к первому
function findMark(root, q) {
const ts = q.toLowerCase().split("&").map(t => t.trim()).filter(Boolean); if (!ts.length) return;
const walk = document.createTreeWalker(root, NodeFilter.SHOW_TEXT), nodes = []; while (walk.nextNode()) nodes.push(walk.currentNode);
const re = new RegExp("(" + ts.map(t => t.replace(/[.*+?^${}()|[\]\\]/g, "\\$&")).join("|") + ")", "gi");
nodes.forEach(n => { if (!re.test(n.textContent)) return; re.lastIndex = 0; const s = document.createElement("span"); s.innerHTML = esc(n.textContent).replace(re, "<mark>$1</mark>"); n.replaceWith(...s.childNodes); });
const m = root.querySelector("mark"); if (m) setTimeout(() => m.scrollIntoView({ block: "center" }), 50); }
```
[[Esc]]