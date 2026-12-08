```
// addTurn: ход — сразу в сеанс, в задание и в диалог — как после чтения сеанса (shown)
func (r *job) addTurn(q *Medium, t Turn) {
if err := arca.AppendFile(q.seans(q.cur), q.record(t)); err != nil {log.Print(err)}
if vs, err := format.Parse(t.Answer); err == nil && !t.Error {t.Answer, _ = shown(vs)}
r.turns, q.turns = append(r.turns, t), append(q.turns, t) }
```
[[AppendFile]] [[Job]] [[Medium]] [[Parse]] [[Record]] [[Seans]] [[Shown]] [[Turn]]
