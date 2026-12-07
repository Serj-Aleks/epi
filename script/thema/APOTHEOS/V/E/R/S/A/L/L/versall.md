```
// versAll: при закрытии сеанса seans — версии всех изменившихся концептов темы (первое закрытие — каждого: начало истории); ошибка — в журнал
func (q *Medium) versAll(seans string) {
n := 0
for _, p := range q.cidx {
	v, err := q.versSnap(p, seans, "", false)
	if err != nil {log.Printf("версия %s: %v", disp.ConceptName(p, ""), err); continue}
	if v != "" {n++}}
if n > 0 {log.Printf("история %s: версий %d (%s)", q.theme, n, seans)} }
```
[[ConceptName]] [[Medium]] [[VersSnap]]
