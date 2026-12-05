```
// favSet: картинка вкладки — url, пусто — знак APOTHEOS (favicon.svg)
function favSet(url) { let l = document.querySelector("link[rel=icon]"); if (!l) { l = document.createElement("link"); l.rel = "icon"; document.head.append(l); } l.href = url || "/favicon.svg"; }
```