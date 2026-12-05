```
// sdictShow: список системных фреймов sdict в панели (кнопка S в шапке)
function sdictShow(back) { if (!back) pPush({ k: "s", a: "", f: "" }); cardName = null; favicon(""); qwestKey = "\u0000s"; clearTimeout(cardTimer); cardTimer = setTimeout(sdictOpen, 0); }
```
[[CardName]] [[CardTimer]] [[Favicon]] [[PPush]] [[QwestKey]] [[SdictOpen]]
