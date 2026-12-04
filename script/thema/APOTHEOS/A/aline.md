```
// aline: значения без строк файла — перевод строки между предикациями (seq: на этом уровне и в блоках [ ]) становится « . »
func aline(vs []format.Value, seq bool) []format.Value {
var out []format.Value
dot := func(v format.Value) bool {return v.Kind == format.Op && v.Text == "."}
for i, v := range vs {
	if seq && i > 0 && v.Line > vs[i-1].End && vs[i-1].End > 0 && !dot(v) && !dot(vs[i-1]) {out = append(out, format.Value{Kind: format.Op, Text: "."})}
	v.Line, v.End, v.Items = 0, 0, aline(v.Items, v.Kind == format.Array)
	out = append(out, v)}; return out }
```
[[Kind]] [[Value]]
