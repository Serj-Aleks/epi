```
// nxNeeds: место над осью и под ней для трёх групп
function nxNeeds(u, m, l) {
const L = nxColumn(new Array(u), new Array(m), new Array(l), 0);
const top = u ? L.upperY : m ? L.middleY : l ? L.lowerY : 0;
const bot = l ? L.lowerY + nxColH(l) : m ? L.middleY + nxColH(m) : u ? L.upperY + nxColH(u) : 0;
return { above: Math.max(0, -top), below: Math.max(0, bot) }; }
```
[[Nxcolh]] [[Nxcolumn]]