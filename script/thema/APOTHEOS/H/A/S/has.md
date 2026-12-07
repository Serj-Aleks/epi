```
// Has, Without: имя в списке; список без имени
func Has(ns []string, n string) bool {for _, x := range ns {if SameTerm(x, n) {return true}}; return false }
```
[[Sameterm]]