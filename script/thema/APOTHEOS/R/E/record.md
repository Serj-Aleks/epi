```
// record: шаг диалога строкой сеанса «[ предикация ] -> интерпретация» — системный фрейм Versus (нечитаемое и ошибка — строками, ошибка — «-> mistk "текст"»); не ответил — строка как есть (в журнал)
func (q *Medium) record(t Turn) string {
e := "@false"
if t.Error {e = "@true"}
v, err := q.core.Invoke("Versus", []format.Value{{Kind: format.String, Text: t.Pred}, {Kind: format.String, Text: t.Answer}, {Kind: format.Literal, Text: e}}, q.cenv)
if err != nil || v.Kind != format.String {log.Printf("Versus: %v", err); return t.Pred + " -> " + t.Answer + "\n"}; return v.Text }
```
[[Invoke]] [[Kind]] [[Medium]] [[Turn]] [[Value]]