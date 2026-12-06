```
// sdictFile: файл системного фрейма — sdict/<первая буква>/<имя>.uic; нет — пусто
func (q *Medium) sdictFile(name string) string {
r, n := utf8.DecodeRuneInString(name)
if n == 0 {return ""}
if p := filepath.Join(q.dir, "sdict", strings.ToUpper(string(r)), strings.ToLower(name)+".uic"); arca.Exists(p) {return p}; return "" }
```
[[Medium]] [[Exists]]