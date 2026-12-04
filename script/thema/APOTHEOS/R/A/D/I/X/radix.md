```
// radix: radix "запрос" — корни лексикона, список показывает панель; ответ — число найденных
func (q *Medium) radix(arg format.Value) (format.Value, bool) {
if arg.Kind != format.Term && arg.Kind != format.String {return format.Value{}, false}
return format.Value{Kind: format.Integer, Text: strconv.Itoa(len(q.radixFind(arg.Text)))}, true }
```
[[Kind]] [[Medium]] [[Radixfind]] [[Value]]