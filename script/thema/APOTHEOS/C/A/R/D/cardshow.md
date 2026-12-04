```
// cardShow: открыть карточку концепта; sys — системного фрейма sdict, даже если в теме есть одноимённый концепт (из списка sdict)
function cardShow(name, back, sys) { if (!back) pPush({ k: "c", a: name, sys: !!sys }); cardName = name; cardSys = !!sys; qwestKey = null; clearTimeout(cardTimer); cardTimer = setTimeout(() => cardOpen(cardName), 0); }
```
[[CardName]] [[CardOpen]] [[CardSys]] [[CardTimer]] [[PPush]] [[QwestKey]]