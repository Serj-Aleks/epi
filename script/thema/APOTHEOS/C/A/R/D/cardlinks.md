```
// cardLinks: ссылки [[Имя]] ведут к концепту
function cardLinks(box) { box.querySelectorAll("a.cref").forEach(a => a.onclick = e => { e.preventDefault(); nxGo(a.dataset.n); }); }
```
[[Nxgo]]