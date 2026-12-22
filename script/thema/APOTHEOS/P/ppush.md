```
// pPush: состояние панели в историю ← (просмотр, без протокола)
function pPush(s) { const t = pstack[pstack.length - 1]; if (!t || t.k !== s.k || t.a !== s.a || !!t.sys !== !!s.sys) { pstack.push(s); if (pstack.length > 50) pstack.shift(); } }
```
[[Pstack]]