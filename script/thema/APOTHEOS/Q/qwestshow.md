```
// qwestShow: список найденного в панели; all — qwizt, во всех темах; "r" — radix, корни лексикона
function qwestShow(qs, back, all) { if (!back) pPush({ k: "q", a: qs, f: "", all }); cardName = null; favicon(""); qwestKey = (all === "r" ? "\u0002" : all ? "\u0001" : "") + qs; clearTimeout(cardTimer); cardTimer = setTimeout(() => qwestOpen(qs, all), 0); }
```
[[CardName]] [[CardTimer]] [[Favicon]] [[PPush]] [[QwestKey]] [[QwestOpen]]
