```
// nexus: nexus Имя — ответ имя концепта, контекст показывает панель (граф и список)
func (q *Medium) nexus(arg format.Value) (format.Value, bool) {
if arg.Kind != format.Term || q.theme == "" {return format.Value{}, false}
p := q.conceptPath(arg.Text)
if p == "" {return format.Value{}, false}; return format.Value{Kind: format.Term, Text: disp.ConceptName(p, "")}, true }
```
[[Conceptname]] [[Conceptpath]] [[Kind]] [[Medium]] [[Value]]