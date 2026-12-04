```
// sorted: имена контекста по алфавиту
func (e *Env) sorted() []string {
ns := append([]string(nil), e.ks[:e.n]...)
for k := range e.vars {ns = append(ns, k)}
sort.Strings(ns); return ns }
```
[[Env]]
