```
// unqualify: «Фрейм.Имя» своего фрейма — короткое имя
func unqualify(vs []format.Value, frame string) []format.Value {
out := make([]format.Value, len(vs))
for i, v := range vs {
	if v.Kind == format.Field {if f, n, ok := strings.Cut(v.Text, "."); ok && format.SameTerm(f, frame) && !strings.Contains(n, ".") {v.Kind, v.Text = format.Term, n}}
	if v.Kind == format.Array || v.Kind == format.Expr || v.Kind == format.Object {v.Items = unqualify(v.Items, frame)}
	out[i] = v}; return out }
```
[[Kind]] [[SameTerm]] [[Value]]
