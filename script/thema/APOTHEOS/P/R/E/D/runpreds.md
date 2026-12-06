```
// runPreds: предикации строки по очереди, на каждую — ход; first — значение первой уже идёт (продолжение снимка, Contin);
// в конце нераспознанное — в ignor.epi как есть, нечитаемое — строкой; снимка больше нет
func (q *Medium) runPreds(r *job, preds []string, first func() (format.Value, error)) {
if len(q.reload) > 0 {q.reloadFrames()}
for i, p := range preds {
	r.rest = preds[i:]
	var v format.Value
	var err error
	if i == 0 && first != nil {v, err = first()} else {v, err = q.in.Run(p, q.env)}
	if len(q.reload) > 0 {q.reloadFrames()}
	t := Turn{Pred: p, Answer: v.String(), Frames: append([]string(nil), q.in.Used...)}
	if err != nil {t.Answer, t.Error = err.Error(), true}
	r.addTurn(q, t)}
for _, u := range q.in.Unknown[min(r.known, len(q.in.Unknown)):] {
	line := u
	if _, err := format.Parse(u); err != nil {line = format.Value{Kind: format.String, Text: u}.String()}
	if e := arca.AppendFile(q.ignor(), line+"\n"); e != nil {log.Print(e)}}
q.dropPendens()
r.done <- r.turns }
```
[[AddTurn]] [[AppendFile]] [[DropPendens]] [[Ignor]] [[Job]] [[Kind]] [[Medium]] [[Parse]] [[ReloadFrames]] [[Run]] [[Turn]] [[Value]] [[Value-string]]
