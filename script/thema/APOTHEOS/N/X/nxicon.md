```
// nxIcon: картинка концепта в div — svg вставляется, остальное через img
function nxIcon(div, url) {
if (!url) return;
fetch(url).then(r => r.ok ? (/svg/.test(r.headers.get("Content-Type") || "") ? r.text().then(t => { div.innerHTML = t; const s = div.querySelector("svg"); if (s) s.setAttribute("style", "width:100%;height:100%;"); }) : (div.innerHTML = `<img src="${url}" style="width:100%;height:100%;object-fit:contain">`)) : 0).catch(() => {}); }
```