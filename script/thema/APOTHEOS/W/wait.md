```
// wait: следующий вопрос или результат
func (q *Medium) wait(r *job) Reply {
select {
case a := <-r.questions:
	q.pending, q.pQuest, q.pOpts, q.pRest = r, a.Text, a.Options, strings.Join(r.rest, " . ")
	q.saveState(); return Reply{Question: a.Text, Options: a.Options}
case ts := <-r.done:
	q.pending, q.pPred, q.pQuest, q.pOpts, q.pRest = nil, "", "", nil, ""
	q.saveState(); return Reply{Turns: ts}} }
```
[[Job]] [[Medium]] [[Reply]] [[SaveState]]