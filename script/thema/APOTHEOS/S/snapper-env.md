```
// env: номер контекста в обходе (корень и нет — не номер)
func (w *snapper) env(e *Env) {
if e == nil || e == w.root {return}
if _, ok := w.envs[e]; ok {return}
w.envs[e] = -1
w.env(e.parent)
for _, k := range e.sorted() {b, _ := e.own(k); w.bind(b)}
w.envs[e], w.el = len(w.el), append(w.el, e)}
```
[[Bind]] [[Env]] [[Own]] [[Snapper]] [[Sorted]]