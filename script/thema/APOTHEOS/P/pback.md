```
// pBack: прежнее состояние панели — карточка, карточка темы, список sdict или список qwest
function pBack() { if (pstack.length < 2) return; pstack.pop(); const s = pstack[pstack.length - 1]; s.k === "c" ? cardShow(s.a, true, s.sys) : s.k === "t" ? themeShow(true) : s.k === "s" ? sdictShow(true) : qwestShow(s.a, true, s.all); }
```
[[CardShow]] [[Pstack]] [[QwestShow]] [[SdictShow]] [[ThemeShow]]