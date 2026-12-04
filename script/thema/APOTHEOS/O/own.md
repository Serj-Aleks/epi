```
// own: связь имени (ключ format.Key) в самом контексте
func (e *Env) own(k string) (*binding, bool) {
for i := 0; i < e.n; i++ {if e.ks[i] == k {return e.bs[i], true}}
b, ok := e.vars[k]; return b, ok }
```
[[Binding]] [[Env]]
