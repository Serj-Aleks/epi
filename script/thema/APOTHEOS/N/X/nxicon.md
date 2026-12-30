```
// nxIcon: картинка концепта в div — svg вставляется без пролога и DOCTYPE (нет viewBox — из width и height, иначе видна только часть рисунка), остальное через img
function nxIcon(div, url) {
if (!url) return;
fetch(url).then(r => r.ok ? (/svg/.test(r.headers.get("Content-Type") || "") ? r.text().then(t => { div.innerHTML = t.slice(Math.max(0, t.indexOf("<svg"))); const s = div.querySelector("svg"); if (s) { const w = parseFloat(s.getAttribute("width")), h = parseFloat(s.getAttribute("height")); if (!s.getAttribute("viewBox") && w > 0 && h > 0) s.setAttribute("viewBox", `0 0 ${w} ${h}`); s.setAttribute("style", "width:100%;height:100%;"); } }) : (div.innerHTML = `<img src="${url}" style="width:100%;height:100%;object-fit:contain">`)) : 0).catch(() => {}); }
```