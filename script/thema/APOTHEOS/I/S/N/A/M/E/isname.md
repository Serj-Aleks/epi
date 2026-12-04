```
// isName: слот — одно имя (терм или поле)
func isName(vs []format.Value) bool { return len(vs) == 1 && (vs[0].Kind == format.Term || vs[0].Kind == format.Field) }
```
[[Kind]] [[Value]]
