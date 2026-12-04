```
// isKey: ключ объектного блока — терм, поле или строка («"7" : …», 26.11: ключи json)
func isKey(items []Value, i int) bool {return IsDef(items, i) || i+1 < len(items) && items[i].Kind == String && items[i+1].Kind == Op && items[i+1].Text == ":" }
```
[[IsDef]] [[Kind]] [[Value]]
