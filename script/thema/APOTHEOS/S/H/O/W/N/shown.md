```
// shown: ответ хода, как его показывает лента — одна строка — её текст, ошибка «mistk "текст"» — текст и флаг ошибки, прочее — каноническая запись
func shown(a []format.Value) (string, bool) {
switch {
case len(a) == 2 && a[0].Text == "mistk" && a[1].Kind == format.String: return a[1].Text, true
case len(a) == 1 && a[0].Kind == format.String: return a[0].Text, false}; return format.Canon(a), false }
```
[[Canon]] [[Kind]] [[Value]]
