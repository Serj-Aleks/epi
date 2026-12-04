```
// text: текст строки (обычной или длинной)
func text(v *format.Value) (string, bool) {
if v == nil || (v.Kind != format.String && v.Kind != format.LongString) {return "", false}; return v.Text, true }
```
[[Kind]] [[Value]]