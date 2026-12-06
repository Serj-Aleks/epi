```
// interrupted: вопрос, который ждал ответа, когда сервер остановили, — в сеанс ошибкой «прервано перезапуском»: сделанное до вопроса уже записано,
// предикация и оставшиеся в строке не выполняются молча — их можно ввести снова (↑)
func (q *Medium) interrupted(rest, quest string) {
t := Turn{Pred: rest, Answer: "прервано перезапуском сервера на вопросе: " + quest, Error: true}
if q.closed {log.Printf("сеанс %s закрыт — прерванное не записано: %s", q.cur, rest); return}
if err := arca.AppendFile(q.seans(q.cur), q.record(t)); err != nil {log.Print(err); return}
q.turns = append(q.turns, t) }
```
[[AppendFile]] [[Medium]] [[Record]] [[Seans]] [[Turn]]