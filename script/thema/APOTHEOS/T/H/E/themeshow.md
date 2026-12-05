```
// themeShow: карточка темы — картинка темы в шапке
function themeShow(back) { if (!back) pPush({ k: "t", a: "", f: "" }); cardName = null; favicon(""); qwestKey = "\u0000t"; clearTimeout(cardTimer); cardTimer = setTimeout(themeOpen, 0); }
```
[[Cardname]] [[Cardtimer]] [[Ppush]] [[Qwestkey]] [[Themeopen]]