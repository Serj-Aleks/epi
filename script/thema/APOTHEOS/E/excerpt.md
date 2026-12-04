```
// excerpt: отрывок вокруг найденного — по 80 знаков с каждой стороны
func excerpt(text, low, t string) string {
pos := strings.Index(low, t)
rs, rp := []rune(text), utf8.RuneCountInString(low[:pos])
a, b := max(rp-80, 0), min(rp+utf8.RuneCountInString(t)+80, len(rs)); return "…" + string(rs[a:b]) + "…" }
```