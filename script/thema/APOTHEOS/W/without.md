```
func Without(ns []string, n string) []string {
var out []string
for _, x := range ns {if !SameTerm(x, n) {out = append(out, x)}}; return out }
```
[[Sameterm]]