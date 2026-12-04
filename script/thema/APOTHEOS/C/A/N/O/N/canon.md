```
// Canon: значения в канонический текст; перевод строки между значениями сохраняется (отделяет предикации)
func Canon(vs []Value) string {
var b strings.Builder
for i, v := range vs {
	if i > 0 {
		if v.Line > vs[i-1].End && vs[i-1].End > 0 {b.WriteString("\n")} else {b.WriteString(" ")}}
	b.WriteString(v.String())}; return b.String() }
```
[[Value]] [[Value-string]]