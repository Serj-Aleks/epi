```
// gidHist: Gid по истории темы theme — имя концепта (строчными) → номер папки с позднейшей (по Tempus) версией под этим именем — и до переименования;
// номер папки → последнее имя в ней (строчными); наибольший номер папки — в gidMax: номер с версиями повторно не выдаётся
func (q *Medium) gidHist(theme string) (map[string]string, map[string]string, error) {
root := filepath.Join(q.themaRoot(), theme, "prtcl", "historia")
es, err := arca.Catalog(root)
if err != nil {return nil, nil, nil}
out, last, when := map[string]string{}, map[string]string{}, map[string]string{}
for _, e := range es {
	if !e.IsDir() {continue}
	n, err := q.gidNum(e.Name())
	if err != nil {return nil, nil, fmt.Errorf("%s: Gid %s: %w", root, e.Name(), err)}
	if n > q.gidMax {q.gidMax = n}
	for _, v := range q.versList(filepath.Join(root, e.Name())) {
		f := filepath.Join(root, e.Name(), v, "versio.epi")
		nm, _ := epiParam(f, "Nomen")
		t, _ := epiParam(f, "Tempus")
		if len(nm) != 1 {continue}
		k, tm := strings.ToLower(nm[0].Text), ""
		if len(t) == 1 {tm = t[0].Text}
		last[e.Name()] = k
		if out[k] == "" || tm > when[k] {out[k], when[k] = e.Name(), tm}}}; return out, last, nil }
```
[[Catalog]] [[EpiParam]] [[GidNum]] [[Medium]] [[ThemaRoot]] [[VersList]]
