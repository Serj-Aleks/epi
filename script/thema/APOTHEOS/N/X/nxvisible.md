```
// nxVisible: соседи узла для подсказки; у темы — её концепты с совпадающими именами
function nxVisible(n, center) {
const nb = n.neighbors || [];
if (n.name === center || n.type === "theme") return nb;
return nb.some(x => x.name === center) ? nb.filter(x => x.name !== center) : []; }
```