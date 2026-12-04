```
// start: интерпретация в отдельной горутине — вопросы диспетчера уходят в браузер, ответы возвращаются
// на каждую предикацию строки свой ответ, в сеанс — сразу (перезапуск сервера не теряет сделанного); непрочитанное — как нераспознанное (вопрос, не ошибка)
func (q *Medium) start(text string) *job {
r := q.newJob(len(q.in.Unknown))
go func() {
	preds, err := disp.Split(text)
	if err != nil {
		q.in.Unreadable(text, err)
		r.addTurn(q, Turn{Pred: text, Answer: "@none"})}
	q.runPreds(r, preds, nil)}(); return r }
```
[[AddTurn]] [[Job]] [[Medium]] [[NewJob]] [[RunPreds]] [[Split]] [[Turn]] [[Unreadable]]