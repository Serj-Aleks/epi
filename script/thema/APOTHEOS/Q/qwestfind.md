```
// qwestFind: найденные концепты текущей темы по запросу q
func (q *Medium) qwestFind(query string) []map[string]string {return q.qwestIn(q.cidx, q.theme, query) }
```
[[Medium]] [[Qwestin]]