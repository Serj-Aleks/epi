```
// nxGroup: узлы столбца с координатой y
function nxGroup(list, y0) { return list.map((n, i) => ({ n, y: y0 + i * (NXG.nodeH + NXG.vSpacing) })); }
```
[[Nxg]]