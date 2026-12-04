```
// nxColumn: y верхней, средней и нижней групп столбца вокруг оси
function nxColumn(upper, middle, lower, yAxis) {
const act = [["upper", nxColH(upper.length)], ["middle", nxColH(middle.length)], ["lower", nxColH(lower.length)]].filter(a => a[1] > 0);
const r = { upperY: 0, middleY: 0, lowerY: 0 };
if (act.length === 1) r[act[0][0] + "Y"] = yAxis - act[0][1] / 2;
if (act.length === 2) { r[act[0][0] + "Y"] = yAxis - NXG.groupGap / 2 - act[0][1]; r[act[1][0] + "Y"] = yAxis + NXG.groupGap / 2; }
if (act.length === 3) { const hM = nxColH(middle.length), midY = yAxis - hM / 2; r.upperY = midY - NXG.groupGap - nxColH(upper.length); r.middleY = midY; r.lowerY = midY + hM + NXG.groupGap; }
return r; }
```
[[Nxcolh]] [[Nxg]]