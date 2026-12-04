```
// serieVal: ряд как значение — строка или список
func serieVal(items []format.Value, str bool) format.Value {
if !str {return format.Value{Kind: format.Array, Items: append([]format.Value{}, items...)}}
var b strings.Builder
for _, it := range items {b.WriteString(it.Text)}; return format.Value{Kind: format.String, Text: b.String()} }
```
[[Kind]] [[Value]]