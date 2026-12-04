```
// qwest: препозиция поиска — операнд не вычисляется (слово, строка, число); ответ — число найденных
func (q *Medium) qwest(arg format.Value) (format.Value, bool) {
if q.theme == "" || arg.Kind != format.Term && arg.Kind != format.String && arg.Kind != format.Integer && arg.Kind != format.Decimal {return format.Value{}, false}
return format.Value{Kind: format.Integer, Text: strconv.Itoa(len(q.qwestFind(arg.Text)))}, true }
```
[[Kind]] [[Medium]] [[Qwestfind]] [[Value]]