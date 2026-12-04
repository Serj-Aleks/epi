```
// congr: структурное равенство — объекты без учёта порядка пар, списки и группы по порядку, остальное — текстом без учёта регистра
func congr(a, b format.Value) bool {
if a.Kind != b.Kind {return false}
switch a.Kind {
case format.Object:
	x, y := a.Entries(), b.Entries()
	if len(x) != len(y) {return false}
	for _, e := range x {
		ok := false
		for _, f := range y {if format.SameTerm(e.Key.Text, f.Key.Text) {ok = congr(format.Value{Kind: format.Expr, Items: e.Value}, format.Value{Kind: format.Expr, Items: f.Value}); break}}
		if !ok {return false}}; return true
case format.Array, format.Expr:
	if len(a.Items) != len(b.Items) {return false}
	for i := range a.Items {if !congr(a.Items[i], b.Items[i]) {return false}}; return true}
return strings.EqualFold(a.Text, b.Text) }
```
[[Entries]] [[Kind]] [[Sameterm]] [[Value]]