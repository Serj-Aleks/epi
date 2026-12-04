```
// ps: параметры фрейма; нет — заводятся
func (b *binding) ps() *pset {
if b.params == nil {b.params = &pset{idx: map[string]int{}}}; return b.params }
```
[[Binding]] [[Pset]]
