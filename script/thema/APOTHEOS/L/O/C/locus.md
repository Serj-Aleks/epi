```
// locus: место концепта темы — папка его файла от папки темы (N/U/M); у концепта лексикона — пусто
func (q *Medium) locus(p string) string {
rel, err := filepath.Rel(q.themaDir(), filepath.Dir(p))
if q.theme == "" || err != nil || strings.HasPrefix(rel, "..") {return ""}; return filepath.ToSlash(rel) }
```
[[Medium]] [[Themadir]]