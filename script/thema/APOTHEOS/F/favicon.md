```
// favicon: картинка вкладки браузера — концепта открытой карточки, без неё — знак APOTHEOS (favicon.svg)
function favicon(url) { let l = document.querySelector("link[rel=icon]"); if (!l) { l = document.createElement("link"); l.rel = "icon"; document.head.append(l); } l.href = url || "/favicon.svg"; }
```