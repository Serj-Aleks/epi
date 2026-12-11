```
// collisIn: место place среди мест коллизии (регистр не важен)
func collisIn(ps []string, place string) bool {for _, p := range ps {if strings.EqualFold(p, place) {return true}}; return false }
```