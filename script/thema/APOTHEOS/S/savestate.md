```
func (q *Medium) saveState() {
str := func(t string) string {return format.Value{Kind: format.String, Text: t}.String()}
ls := []string{"Thema : " + str(q.theme), "Seans : " + str(q.cur)}
if q.pRest != "" {ls = append(ls, "Pendens : "+format.Canon([]format.Value{strList([]string{q.pRest, q.pQuest})}))}
if q.gidMax >= 0 {if g, err := q.gauss(q.gidMax, gidWidth); err == nil {ls = append(ls, gidMaxName+" : "+str(g))}}
arca.WriteLines(q.statePath(), ls) }
```
[[Canon]] [[Gauss]] [[GidMaxName]] [[GidWidth]] [[Kind]] [[Medium]] [[StatePath]] [[StrList]] [[Value]] [[Value-string]] [[WriteLines]]
