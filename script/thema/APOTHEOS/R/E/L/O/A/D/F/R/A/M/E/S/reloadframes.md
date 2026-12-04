```
// reloadFrames: фреймы reload — из файла в контекст темы заново (вопросов и записи нет); ошибка — в журнал
func (q *Medium) reloadFrames() {
on, of, ak := q.in.OnParam, q.in.OnFrame, q.in.Ask
q.in.OnParam, q.in.OnFrame, q.in.Ask = nil, nil, nil
defer func() {q.in.OnParam, q.in.OnFrame, q.in.Ask = on, of, ak}()
link := func(k string) bool {_, ok := q.linkRoot(k); return ok}
for _, f := range q.reload {
	ms, _, err := readModelsAt(q.conceptPath(f))
	if err == nil {err = q.in.LoadFrame(q.env, f, ms, link)}
	if err != nil {log.Printf("%s: %v", f, err)}}
q.reload = nil }
```
[[ConceptPath]] [[LinkRoot]] [[LoadFrame]] [[Medium]] [[ReadModelsAt]]
