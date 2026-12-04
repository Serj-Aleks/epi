```
// upperFirst: первая буква прописная
func upperFirst(s string) string {
r := []rune(s)
if len(r) > 0 {r[0] = unicode.ToUpper(r[0])}; return string(r) }
```