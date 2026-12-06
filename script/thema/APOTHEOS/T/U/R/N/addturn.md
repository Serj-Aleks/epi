```
// addTurn: ход — в задание, в диалог и сразу в сеанс
func (r *job) addTurn(q *Medium, t Turn) {
r.turns, q.turns = append(r.turns, t), append(q.turns, t)
if err := arca.AppendFile(q.seans(q.cur), q.record(t)); err != nil {log.Print(err)} }
```
[[AppendFile]] [[Job]] [[Medium]] [[Record]] [[Seans]] [[Turn]]