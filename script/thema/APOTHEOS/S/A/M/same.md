```
func same(a, b []Value) bool {
if len(a) != len(b) {return false}
for i := range a {if a[i].Kind != b[i].Kind || a[i].Text != b[i].Text || !same(a[i].Items, b[i].Items) {return false}}; return true }
```
[[Value]]