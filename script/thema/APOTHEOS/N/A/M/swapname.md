```
// swapName: значения с именем old заменой на name — терм целиком и каждая часть поля (Old.Old → New.New); вглубь блоков
func swapName(vs []format.Value, old, name string) []format.Value {
out := make([]format.Value, len(vs))
for i, v := range vs {
	switch v.Kind {
	case format.Term: if format.SameTerm(v.Text, old) {v.Text = name}
	case format.Field, format.GetField:
		p := strings.TrimPrefix(v.Text, ":")
		parts := strings.Split(p, ".")
		for j := range parts {if format.SameTerm(parts[j], old) {parts[j] = name}}
		v.Text = strings.TrimSuffix(v.Text, p) + strings.Join(parts, ".")
	case format.Array, format.Object, format.Expr: v.Items = swapName(v.Items, old, name)}
	out[i] = v}; return out }
```
[[Kind]] [[SameTerm]] [[Value]]
