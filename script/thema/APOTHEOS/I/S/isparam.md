```
// IsParam: строка концепта — параметр «Имя : значение» или «Имя :» (имя с прописной, без точки), иначе тело фрейма
func IsParam(l string) bool {
f := strings.Fields(l)
if len(f) < 2 || f[1] != ":" || strings.Contains(f[0], ".") {return false}
r, _ := utf8.DecodeRuneInString(f[0]); return unicode.IsUpper(r) }
```

