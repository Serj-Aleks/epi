```
// annal: ход вне задания — в сеанс и в диалог (прерванное; правки из интерфейса — спутник, ситуация, тема: хроника действий, без содержания); сеанса нет или закрыт — false
func (q *Medium) annal(t Turn) bool {
if q.cur == "" || q.closed {return false}
if err := arca.AppendFile(q.seans(q.cur), q.record(t)); err != nil {log.Print(err); return false}
if vs, err := format.Parse(t.Answer); err == nil && !t.Error {t.Answer, _ = shown(vs)}
q.turns = append(q.turns, t); return true }
```
[[AppendFile]] [[Medium]] [[Parse]] [[Record]] [[Seans]] [[Shown]] [[Turn]]
