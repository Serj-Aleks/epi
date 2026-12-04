```
// tabsOf: дочерние концепта (обратный Taxon) — сначала по I-sort, остальные в алфавите темы; порядок даёт сервер (системный фрейм Dispos)
async function tabsOf(c) {
return api("/api/children?tabs=1&name=" + encodeURIComponent(c.name)).catch(() => []); }
```
[[Api]]