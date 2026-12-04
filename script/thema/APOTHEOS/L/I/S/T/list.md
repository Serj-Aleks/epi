```
// list: сеансы протокола, новые первыми; закрытый — файл только для чтения — системный фрейм Seans (пары «имя, закрыт»)
func (q *Medium) list() ([]SeansRow, error) {
if q.theme == "" {return nil, nil}
v, err := q.core.Invoke("Seans", []format.Value{{Kind: format.String, Text: q.theme}}, q.cenv)
if err != nil {return nil, err}
var ss []SeansRow
for _, p := range v.Items {if len(p.Items) == 2 {ss = append(ss, SeansRow{Name: p.Items[0].Text, Closed: p.Items[1].Text == "@true"})}}; return ss, nil }
```
[[Invoke]] [[Kind]] [[Medium]] [[SeansRow]] [[Value]]
