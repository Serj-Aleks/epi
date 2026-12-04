```
// bind: номер связи в обходе — с её контекстом и параметрами
func (w *snapper) bind(b *binding) {
if b == nil {return}
if _, ok := w.binds[b]; ok {return}
w.binds[b] = len(w.bl)
w.bl = append(w.bl, b)
w.env(b.env)
if p := b.params; p != nil {
	if _, ok := w.psets[p]; !ok {
		w.psets[p], w.pl = len(w.pl), append(w.pl, p)
		for _, c := range p.cells {w.bind(c)}}}}
```
[[Binding]] [[Snapper]] [[Snapper-env]]
