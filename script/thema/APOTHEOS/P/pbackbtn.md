```
// pBackBtn: кнопка ←
function pBackBtn() { const b = document.createElement("button"); b.textContent = "←"; b.title = "back"; b.disabled = pstack.length < 2; b.onclick = pBack; return b; }
```
[[Pback]] [[Pstack]]