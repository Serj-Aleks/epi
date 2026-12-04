```
// invOf: обратный список связи param у концепта name, в алфавите темы — в теме; у корня лексикона (концепта темы с таким именем нет) обратный Radix — по всем темам
func (q *Medium) invOf(param, name string) []string {
l, k := format.Key(param), strings.ToLower(name)
out := append([]string(nil), q.inv[l][k]...)
if l == "Radix" && q.cidx[k] == "" {out = q.rootInv(name)}
sort.SliceStable(out, func(i, j int) bool {return q.aLess(out[i], out[j])}); return out }
```
[[ALess]] [[Key]] [[Medium]] [[RootInv]]
