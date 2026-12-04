```
// jsonAny: значение для записи json — объект словарём (ключи по порядку, как пишет Go), остальное — как есть; ok — значение записывается в json
func jsonAny(v format.Value) (any, bool) {
switch v.Kind {
case format.Object:
	m := map[string]any{}
	for _, e := range v.Entries() {
		if len(e.Value) != 1 {return nil, false}
		x, ok := jsonAny(e.Value[0])
		if !ok {return nil, false}
		m[e.Key.Text] = x}; return m, true
case format.Array:
	l := []any{}
	for _, it := range v.Items {x, ok := jsonAny(it); if !ok {return nil, false}; l = append(l, x)}; return l, true
case format.String, format.LongString, format.Term: return v.Text, true
case format.Integer, format.Decimal: return json.Number(v.Text), true
case format.Literal:
	switch v.Text {case "@true": return true, true; case "@false": return false, true; case "@none": return nil, true}}; return nil, false }
```
[[Entries]] [[Kind]] [[Value]]
