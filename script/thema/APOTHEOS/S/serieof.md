```
// serieOf: ряд значения — литеры строки или элементы списка; str — строка
func serieOf(v *format.Value) (items []format.Value, str bool, ok bool) {
if v == nil {return nil, false, false}
switch v.Kind {
case format.String, format.LongString:
	for _, r := range v.Text {items = append(items, format.Value{Kind: format.String, Text: string(r)})}; return items, true, true
case format.Array: return v.Items, false, true}; return nil, false, false }
```
[[Kind]] [[Value]]