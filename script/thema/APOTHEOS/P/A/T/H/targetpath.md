```
// targetPath: файл цели t связи: концепт темы, если он есть, иначе — в root
func (q *Medium) targetPath(root, t string) string {
if p := q.conceptFile(t); arca.Exists(p) {return p}; return q.letterPath(root, t) }
```
[[Conceptfile]] [[Exists]] [[Letterpath]] [[Medium]]