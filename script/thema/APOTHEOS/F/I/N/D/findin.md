```
// findIn: поиск внутри концепта — в имени и спутниках md, html, json, xml, txt концепта и синонимов
// каждое слово запроса (& — и) в одном месте; ответ — концепт, тип спутника, отрывок
func (q *Medium) findIn(name, query string) []map[string]string {
p := q.conceptPath(name)
out := []map[string]string{}
ts := qterms(query)
if p == "" || len(ts) == 0 {return out}
paths := []string{p}
as := disp.ReadLink(p, "Alias")
for _, a := range as {if ap := q.conceptPath(a); ap != "" && !format.Has(paths, ap) {paths = append(paths, ap)}}
for _, cp := range paths {
	n := disp.ConceptName(cp, "")
	if every(strings.ToLower(n), ts) {out = append(out, map[string]string{"name": n, "type": "", "excerpt": ""})}
	for _, ty := range qwestTypes {
		b, err := arca.Read(strings.TrimSuffix(cp, ".uic") + "." + ty)
		if err != nil {continue}
		text := qtext(string(b))
		low := strings.ToLower(text)
		if every(low, ts) {out = append(out, map[string]string{"name": n, "type": ty, "excerpt": excerpt(text, low, ts[0])})}}}; return out }
```
[[ConceptName]] [[ConceptPath]] [[Every]] [[Excerpt]] [[Has]] [[Medium]] [[Qterms]] [[Qtext]] [[QwestTypes]] [[Read]] [[ReadLink]]
