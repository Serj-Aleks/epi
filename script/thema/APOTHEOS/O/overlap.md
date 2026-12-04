```
// overlap: слова совпадают по первым deep литерам, слово короче deep — только целиком (как wordEq, lense.js) — системный фрейм Concord (с Analog);
// a, b — списки списков слов (tokens); Concord не ответил — нет (в журнал)
func (q *Medium) overlap(a, b format.Value, deep int) bool {
v, err := q.core.Invoke("Concord", []format.Value{a, b, {Kind: format.Integer, Text: strconv.Itoa(deep)}}, q.cenv)
if err != nil {log.Printf("Concord: %v", err); return false}; return v.Kind == format.Literal && v.Text == "@true" }
```
[[Invoke]] [[Kind]] [[Medium]] [[Value]]
