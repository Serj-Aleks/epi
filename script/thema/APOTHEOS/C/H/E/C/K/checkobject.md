```
// checkObject: объектный блок — определения «Ключ : значение» (ключ — терм, поле или строка), значение — до следующего определения
func checkObject(items []Value, line, col int) error {
if len(items) > 0 && !isKey(items, 0) {return &Error{items[0].Line, items[0].Col, "объектный блок должен начинаться с определения «Ключ : значение»"}}
for i := 0; i < len(items); i++ {
	if isKey(items, i) {
		if i+2 == len(items) || isKey(items, i+2) {return &Error{items[i].Line, items[i].Col, fmt.Sprintf("у «%s» нет значения", items[i].Text)}}
		i++}}; return nil }
```
[[Error]] [[IsKey]] [[Value]]
