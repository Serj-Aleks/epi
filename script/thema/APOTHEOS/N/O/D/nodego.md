```
// nodeGo: щелчок по узлу — тема открывает свою карточку, концепт другой темы переключает тему
async function nodeGo(n) { if (n.type === "theme") { if (n.name !== last.theme) await act("/api/thema/open", { name: n.name }); themeShow(); return; }
if (n.theme && n.theme !== last.theme) await act("/api/thema/open", { name: n.theme }); nxGo(n.name); }
```
[[Act]] [[Last]] [[Nxgo]] [[Themeshow]]