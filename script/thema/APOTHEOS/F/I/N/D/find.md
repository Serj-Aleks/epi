```
// find: связь имени в иерархии контекстов и её контекст
func (e *Env) find(name string) (*binding, *Env) {
k := format.Key(name)
for c := e; c != nil; c = c.parent {if b, ok := c.own(k); ok {return b, c}}; return nil, nil }
```
[[Binding]] [[Env]] [[Key]] [[Own]]
