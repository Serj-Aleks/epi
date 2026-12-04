```
// place: имя в самом контексте — без поиска по иерархии и без смены версии (set; контекст вызова, пока тело не выполняется)
func (e *Env) place(k string, b *binding) {
for i := 0; i < e.n; i++ {if e.ks[i] == k {e.bs[i] = b; return}}
if _, ok := e.vars[k]; ok || e.n == len(e.ks) {if e.vars == nil {e.vars = map[string]*binding{}}; e.vars[k] = b; return}
e.ks[e.n], e.bs[e.n] = k, b
e.n++ }
```
[[Binding]] [[Env]]
