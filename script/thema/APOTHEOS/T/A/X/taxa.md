```
// данные линз карточки: таксоны, дочерние, процесс и ситуации, словари, алфавит темы
// taxa: таксоны темы — концепты с параметром Rank, имя, цвет, картинка, в алфавите темы
func (q *Medium) taxa() []map[string]string {
out := []map[string]string{}
for _, p := range q.cidx {
	if setting(p, "Rank") == "" {continue}
	n := disp.ConceptName(p, "")
	t := map[string]string{"name": n, "color": setting(p, "Color")}
	if q.iconFile(n, false) != "" {t["icon"] = "/api/icon?name=" + n}
	out = append(out, t)}
sort.Slice(out, func(i, j int) bool {return q.aLess(out[i]["name"], out[j]["name"])}); return out }
```
[[ALess]] [[ConceptName]] [[IconFile]] [[Medium]] [[Setting]]