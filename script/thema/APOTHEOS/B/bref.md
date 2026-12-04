```
// bref: ссылка на связь (нет — @none)
func (w *snapper) bref(b *binding) format.Value {
if b == nil {return none}; return vterm(w.gidx[w.bo+w.binds[b]]) }
```
[[Binding]] [[None]] [[Snapper]] [[Value]] [[Vterm]]