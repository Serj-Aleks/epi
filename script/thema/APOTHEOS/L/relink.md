```
// relink: скопированный концепт name (файл dst) — в указатель, его прямые списки — в обратные темы (moveInverse), трансклюзии, контекст
func (q *Medium) relink(name, dst string) {
q.cidx[strings.ToLower(name)] = dst
if b, err := arca.Read(dst); err == nil {for l, d := range linkScan(b) {q.moveInverse(l, name, nil, d)}}
if ns := q.transcl(dst); len(ns) > 0 {q.tidx[strings.ToLower(name)] = ns}
on, of := q.in.OnParam, q.in.OnFrame
q.in.OnParam, q.in.OnFrame = nil, nil
q.loadConceptsIn(q.in, q.env, dst)
q.in.OnParam, q.in.OnFrame = on, of }
```
[[LinkScan]] [[LoadConceptsIn]] [[Medium]] [[MoveInverse]] [[Read]] [[Transcl]]
