```
// every: все слова ts — в строке s
func every(s string, ts []string) bool {for _, t := range ts {if !strings.Contains(s, t) {return false}}; return true }
```