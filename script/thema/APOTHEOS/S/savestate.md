```
// saveState: state.epi — тема, сеанс, вопрос (Pendens), наибольший Gid (Gidmax); нулевой день Nuld — как в файле (автор правит его сам), нет — по умолчанию
func (q *Medium) saveState() {
str := func(t string) string {return format.Value{Kind: format.String, Text: t}.String()}
ls := []string{"Thema : " + str(q.theme), "Seans : " + str(q.cur)}
if q.pRest != "" {ls = append(ls, "Pendens : "+format.Canon([]format.Value{strList([]string{q.pRest, q.pQuest})}))}
if q.gidMax >= 0 {if g, err := q.gauss(q.gidMax, gidWidth); err == nil {ls = append(ls, gidMaxName+" : "+str(g))}}
nd := nuldDefault
if v, ok := epiParam(q.statePath(), nuldName); ok && len(v) == 1 {nd = v[0].Text}
ls = append(ls, nuldName+" : "+str(nd))
arca.WriteLines(q.statePath(), ls) }
```
[[Canon]] [[EpiParam]] [[Gauss]] [[GidMaxName]] [[GidWidth]] [[Kind]] [[Medium]] [[NuldName]] [[StatePath]] [[StrList]] [[Value]] [[Value-string]] [[WriteLines]]
