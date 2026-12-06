```
func (q *Medium) saveState() {
str := func(t string) string {return format.Value{Kind: format.String, Text: t}.String()}
ls := []string{"Thema : " + str(q.theme), "Seans : " + str(q.cur)}
if q.pRest != "" {ls = append(ls, "Pendens : "+format.Canon([]format.Value{strList([]string{q.pRest, q.pQuest})}))}
arca.WriteLines(q.statePath(), ls) }
```
[[Canon]] [[Kind]] [[Medium]] [[StatePath]] [[StrList]] [[Value]] [[Value-string]] [[WriteLines]]