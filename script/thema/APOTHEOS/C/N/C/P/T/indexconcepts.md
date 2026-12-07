```
// indexConcepts: указатель концептов темы, обратные связи (invIndex; корни — заново при обращении), трансклюзии
func (q *Medium) indexConcepts() {q.cidx = arca.ThemeIndex(q.themaDir()); q.inv, q.rinv = invIndex(q.cidx), nil; q.indexTranscl() }
```
[[IndexTranscl]] [[InvIndex]] [[Medium]] [[ThemaDir]] [[ThemeIndex]]