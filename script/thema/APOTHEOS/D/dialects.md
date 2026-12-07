```
// dialects: корень p и его синонимы — концепты каждого корня (обратный Radix) по темам, где есть их концепт; тема "" — концепта нет нигде
func (q *Medium) dialects(p string) []map[string]any {
ts, _ := q.themes()
idx := map[string]map[string]string{}
for _, t := range ts {idx[t] = conceptIndex(filepath.Join(q.themaRoot(), t))}
roots := []string{disp.ConceptName(p, "")}
as := disp.ReadLink(p, "Alias")
for _, a := range as {if strings.HasPrefix(q.conceptPath(a), filepath.Join(q.dir, "lexic", "radix")) && !format.Has(roots, a) {roots = append(roots, a)}}
var out []map[string]any
for _, r := range roots {
	cs := q.rootInv(r)
	var nodes []gnode
	for _, w := range cs {
		n := 0
		for _, t := range ts {if c, ok := idx[t][strings.ToLower(w)]; ok && format.SameTerm(c, w) {nodes = append(nodes, gnode{Name: w, Theme: t}); n++}}
		if n == 0 {nodes = append(nodes, gnode{Name: w})}}
	out = append(out, map[string]any{"root": r, "concepts": nodes})}; return out }
```
[[ConceptIndex]] [[ConceptName]] [[ConceptPath]] [[Gnode]] [[Has]] [[Medium]] [[ReadLink]] [[RootInv]] [[SameTerm]] [[ThemaRoot]] [[Themes]]