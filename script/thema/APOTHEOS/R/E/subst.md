```
// subst: замена — роли заменяются связанными значениями, последовательность вставляется на место роли
func subst(vs []format.Value, bind map[string][]format.Value, role func(format.Value) (string, bool, bool)) []format.Value {
var out []format.Value
for _, v := range vs {
	if k, _, ok := role(v); ok {if got, done := bind[k]; done {out = append(out, got...); continue}}
	if v.Kind == format.Array || v.Kind == format.Object || v.Kind == format.Expr {v.Items = subst(v.Items, bind, role)}
	out = append(out, v)}; return out }
```
[[Kind]] [[Value]]