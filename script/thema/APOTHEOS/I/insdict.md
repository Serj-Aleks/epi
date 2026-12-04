```
// inSdict: файл лежит в системной папке sdict (не меняется в script)
func (q *Medium) inSdict(p string) bool { return p != "" && strings.HasPrefix(p, filepath.Join(q.dir, "sdict")+string(filepath.Separator)) }
```
[[Medium]]