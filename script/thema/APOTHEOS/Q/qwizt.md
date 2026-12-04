```
// qwizt: поиск во всех темах, как qwest; ответ — число найденных
func (q *Medium) qwizt(arg format.Value) (format.Value, bool) {
if arg.Kind != format.Term && arg.Kind != format.String && arg.Kind != format.Integer && arg.Kind != format.Decimal {return format.Value{}, false}
return format.Value{Kind: format.Integer, Text: strconv.Itoa(len(q.qwizFind(arg.Text)))}, true }
```
[[Kind]] [[Medium]] [[Qwizfind]] [[Value]]