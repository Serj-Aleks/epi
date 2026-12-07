```
// qwizFind: найденные концепты всех тем (qwizt), в каждой строке её тема; нет — пустой список
func (q *Medium) qwizFind(query string) []map[string]string {
ts, _ := q.themes()
out := []map[string]string{}
for _, t := range ts {idx := q.cidx; if t != q.theme {idx = arca.ThemeIndex(filepath.Join(q.themaRoot(), t))}; out = append(out, q.qwestIn(idx, t, query)...)}; return out }
```
[[Medium]] [[Qwestin]] [[Themaroot]] [[Themeindex]] [[Themes]]