```
// conceptFile: файл концепта темы — по указателю (клон лежит по пути другого концепта), иначе по буквам имени
func (q *Medium) conceptFile(name string) string {
if p, ok := q.cidx[strings.ToLower(name)]; ok {return p}; return q.letterPath(q.themaDir(), name) }
```
[[Letterpath]] [[Medium]] [[Themadir]]