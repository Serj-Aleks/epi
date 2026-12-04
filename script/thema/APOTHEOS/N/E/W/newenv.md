```
// NewEnv: контекст, дочерний к parent
func NewEnv(parent *Env) *Env { return &Env{parent: parent} }
```
[[Env]]