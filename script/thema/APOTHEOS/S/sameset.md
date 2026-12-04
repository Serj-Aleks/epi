```
// sameSet: те же строки без учёта порядка и регистра
func sameSet(a, b []string) bool {
if len(a) != len(b) {return false}
m := map[string]int{}
for _, x := range a {m[strings.ToLower(x)]++}
for _, x := range b {if m[strings.ToLower(x)]--; m[strings.ToLower(x)] < 0 {return false}}; return true }
```