```
// cardCss: стиль концепта (спутник css) — body, html, :root относятся к карточке, остальное внутри неё
function cardCss(css) {
let st = document.getElementById("ccss");
if (!st) { st = document.createElement("style"); st.id = "ccss"; document.head.append(st); }
st.textContent = (css || "").replace(/\/\*[\s\S]*?\*\//g, "").split("}").map(r => { const i = r.indexOf("{"); if (i < 0) return r;
  const sel = r.slice(0, i).trim(); if (!sel || sel.startsWith("@")) return r;
  return sel.split(",").map(s => s.trim().replace(/^(html|body|:root)\b/, "#card")).map(s => s.startsWith("#card") ? s : "#card " + s).join(", ") + " " + r.slice(i); }).join("}"); }
```