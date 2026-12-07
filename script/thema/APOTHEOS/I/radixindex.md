```
// radixIndex: обратный Radix корней лексикона — проход по прямым спискам всех тем; цель, которая в той теме концепт, — не корень
func (q *Medium) radixIndex() {
q.rinv = map[string][]string{}
ts, _ := q.themes()
for _, t := range ts {
	idx := arca.ThemeIndex(filepath.Join(q.themaRoot(), t))
	for k, ns := range invIndex(idx)["Radix"] {
		if idx[k] != "" {continue}
		for _, n := range ns {if !format.Has(q.rinv[k], n) {q.rinv[k] = append(q.rinv[k], n)}}}}
for _, ns := range q.rinv {sort.Strings(ns)} }
```
[[Has]] [[InvIndex]] [[Medium]] [[ThemaRoot]] [[ThemeIndex]] [[Themes]]