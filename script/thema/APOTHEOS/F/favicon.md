```
// favicon: картинка вкладки браузера — концепта открытой карточки; без неё — картинка текущей темы, у темы нет — знак APOTHEOS (favicon.svg); ответ сервера опоздал (открылась карточка, сменилась тема) — не ставится
function favicon(url) { if (url || !last || !last.theme) return favSet(url); const th = last.theme, t = "/api/themeicon?name=" + encodeURIComponent(th); fetch(t).then(r => r.ok, () => false).then(ok => { if (!cardName && last && last.theme === th) favSet(ok ? t : ""); }); }
```
[[CardName]] [[FavSet]] [[Last]]
