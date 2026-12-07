```
// gidFile: реестр Gid темы theme — prtcl/gid.epi, строки «Имя : Gid»
func (q *Medium) gidFile(theme string) string {return filepath.Join(q.themaRoot(), theme, "prtcl", "gid.epi") }
```
[[Medium]] [[ThemaRoot]]
