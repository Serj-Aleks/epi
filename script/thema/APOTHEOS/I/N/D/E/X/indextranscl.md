```
// indexTranscl: указатель трансклюзий темы — вычисляемая связь, в файлы не пишется
func (q *Medium) indexTranscl() {
q.tidx = map[string][]string{}
for k, p := range q.cidx {if ns := q.transcl(p); len(ns) > 0 {q.tidx[k] = ns}} }
```
[[Medium]] [[Transcl]]