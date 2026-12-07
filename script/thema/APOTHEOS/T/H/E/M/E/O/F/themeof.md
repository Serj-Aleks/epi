```
// themeOf: тема файла концепта path — первая папка от папки тем; не в темах — пусто
func (q *Medium) themeOf(path string) string {
r, err := filepath.Rel(q.themaRoot(), path)
if err != nil || strings.HasPrefix(r, "..") {return ""}
t, _, ok := strings.Cut(filepath.ToSlash(r), "/")
if !ok {return ""}; return t }
```
[[Medium]] [[ThemaRoot]]
