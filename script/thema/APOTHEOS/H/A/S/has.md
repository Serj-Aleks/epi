```
// has, without: имя в списке; список без имени
func has(ns []string, n string) bool {for _, x := range ns {if format.SameTerm(x, n) {return true}}; return false }
```
[[Sameterm]]