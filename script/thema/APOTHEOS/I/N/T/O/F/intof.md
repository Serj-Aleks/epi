```
// intOf: целое значение
func intOf(v format.Value) (int, bool) {
var n int
if v.Kind != format.Integer {return 0, false}
_, err := fmt.Sscan(v.Text, &n); return n, err == nil }
```
[[Kind]] [[Value]]
