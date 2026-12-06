```
// themesInfo: темы для карточки темы — имя, картинка, число концептов, таксонов, спутников и сеансов, последний сеанс
func (q *Medium) themesInfo() []map[string]any {
ts, _ := q.themes()
out := []map[string]any{}
for _, t := range ts {
	dir := filepath.Join(q.themaRoot(), t)
	nc, nt, ns, nm, last := 0, 0, 0, 0, ""
	arca.Walk(dir, func(path string, d os.DirEntry, err error) error {
		if err != nil {return nil}
		if d.IsDir() && d.Name() == "prtcl" {
			es, _ := arca.Catalog(path)
			for _, e := range es {if strings.HasPrefix(e.Name(), "seans-") {nm++; if e.Name() > last {last = e.Name()}}}; return filepath.SkipDir}
		if d.IsDir() || filepath.Dir(path) == dir {return nil}
		if strings.HasSuffix(path, ".uic") {nc++; if setting(path, "Rank") != "" {nt++}} else {ns++}; return nil})
	r := map[string]any{"name": t, "concepts": nc, "taxa": nt, "sats": ns, "seans": nm, "last": strings.TrimSuffix(strings.TrimPrefix(last, "seans-"), ".epi")}
	if q.themeIcon(t) != "" {r["icon"] = "/api/themeicon?name=" + t}
	out = append(out, r)}; return out }
```
[[Catalog]] [[Medium]] [[Setting]] [[ThemaRoot]] [[ThemeIcon]] [[Themes]] [[Walk]]
