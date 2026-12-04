```
// held: параметр по ключу (format.Key); нет — nil
func (p *pset) held(k string) *binding {
if p == nil {return nil}
if i, ok := p.idx[k]; ok && i < len(p.cells) {return p.cells[i]}; return nil }
```
[[Binding]] [[Pset]]
