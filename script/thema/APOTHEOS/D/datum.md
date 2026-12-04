```
// datum: значение — данные, в узлы не разбирается (block отдаёт его сразу)
func datum(v format.Value) bool {
switch v.Kind {case format.Expr, format.LitTerm, format.GetTerm, format.Term, format.Field, format.Op: return false}; return true }
```
[[Kind]] [[Value]]
