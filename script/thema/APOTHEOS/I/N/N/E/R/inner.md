```
// inner: слот в внешних скобках — без них (в слоте скобки не нужны)
func inner(vs []format.Value) []format.Value {
if len(vs) == 1 && vs[0].Kind == format.Expr {return vs[0].Items}; return vs }
```
[[Kind]] [[Value]]
