```
// aequa: значения равны — термы без учёта регистра (кроме первой литеры), остальное — каноническим текстом
func aequa(a, b []format.Value) bool {
if len(a) != len(b) {return false}
for i := range a {
	if (a[i].Kind == format.Term || a[i].Kind == format.Field) && a[i].Kind == b[i].Kind {if !format.SameTerm(a[i].Text, b[i].Text) {return false}; continue}
	if format.Canon(a[i:i+1]) != format.Canon(b[i:i+1]) {return false}}; return true }
```
[[Canon]] [[Kind]] [[Sameterm]] [[Value]]