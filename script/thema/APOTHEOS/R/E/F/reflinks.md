```
// refLinks: ссылки [[Имя]] — на концепт (md и html)
function refLinks(s) { return s.replace(/\[\[([^\]]+)\]\]/g, (_, n) => `<a href="#" class="cref" data-n="${esc(n.trim())}">${esc(n.trim())}</a>`); }
```
[[Esc]]