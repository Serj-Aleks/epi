```
// flagOf: значение — флаг @true / @false
func flagOf(v *format.Value) (bool, bool) {
if v == nil || v.Kind != format.Literal {return false, false}
switch v.Text {
case "@true": return true, true
case "@false": return false, true}; return false, false }
```
[[Kind]] [[Value]]