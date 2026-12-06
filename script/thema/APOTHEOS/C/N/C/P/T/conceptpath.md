```
// conceptPath: файл существующего концепта в теме, в лексиконе (radix) или системный фрейм (sdict); "" — концепта нет
func (q *Medium) conceptPath(name string) string {
if p := q.conceptFile(name); arca.Exists(p) {return p}
if p := q.letterPath(filepath.Join(q.dir, "lexic", "radix"), name); arca.Exists(p) {return p}; return q.sdictFile(name) }
```
[[Conceptfile]] [[Exists]] [[Letterpath]] [[Medium]] [[SdictFile]]