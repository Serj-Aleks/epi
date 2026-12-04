```
// findFrame: фрейм по имени или синониму (Alias) и имя самого фрейма; собственное имя важнее синонима
func (e *Env) findFrame(name string) (*binding, string) {
if b, _ := e.find(name); b != nil {return b, name}
for c := e; c != nil; c = c.parent {
	for _, k := range c.sorted() {if b, _ := c.own(k); b.params.held(aliasParam) != nil && hasTerm(b.params.held(aliasParam).pred, name) {return b, k}}}; return nil, name }
```
[[AliasParam]] [[Binding]] [[Env]] [[Find]] [[HasTerm]] [[Held]] [[Own]] [[Sorted]]
