```
// inclLists: прямой (кого включает) и обратный (кто включает) списки трансклюзий концепта
func (q *Medium) inclLists(name string) ([]string, []string) {
k := strings.ToLower(name)
var inv []string
for o, ns := range q.tidx {if o != k && has(ns, name) {inv = append(inv, conceptName(q.cidx[o], ""))}}
sort.Strings(inv); return q.tidx[k], inv }
```
[[Conceptname]] [[Has]] [[Medium]]