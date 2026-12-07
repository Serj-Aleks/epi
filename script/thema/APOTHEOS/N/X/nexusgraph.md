```
// nexusGraph: граф — оси nw, wt, sw, nr: Radix, Attrib, Taxon, Preposit или по N-west, West, S-west, Nord
// слева и сверху обратные списки, справа и снизу прямые, остальное — extra; узлы — только существующие концепты;
// по Radix — и концепты других тем (корни общие), с темой
// соседи узла по той же связи — у входящего его прямой список, у исходящего обратный (в обоих есть центр), у центра — синонимы; Transcl вычисляется; Nord : Themes — ось тем
func (q *Medium) nexusGraph(name string, sys bool) map[string]any {
path := q.pathOf(name, sys)
if path == "" {return map[string]any{"found": false}}
mk := func(n string) (gnode, string, bool) {
	p := q.conceptPath(n)
	if p == "" {return gnode{}, "", false}
	g := gnode{Name: disp.ConceptName(p, ""), Color: setting(p, "Color")}
	if q.iconFile(n, false) != "" {g.Icon = "/api/icon?name=" + n}; return g, p, true}
var idx map[string]map[string]string
other := func(n string) string {
	if idx == nil {idx = map[string]map[string]string{}; ts, _ := q.themes(); for _, t := range ts {if t != q.theme {idx[t] = conceptIndex(filepath.Join(q.themaRoot(), t))}}}
	for t, ix := range idx {if c, ok := ix[strings.ToLower(n)]; ok && format.SameTerm(c, n) {return t}}; return ""}
resolve := func(ns []string, slot string, inv bool) []gnode {
	out := []gnode{}
	for _, n := range ns {
		g, p, ok := mk(n)
		if !ok {if slot == "Radix" {if t := other(n); t != "" {out = append(out, gnode{Name: n, Theme: t})}}; continue}
		if slot != "" {nd := disp.ReadLink(p, slot); if inv {nd = q.invOf(slot, n)}; if slot == "Transcl" {d, i := q.inclLists(n); nd = d; if inv {nd = i}}; for _, x := range nd {
			if xg, _, ok := mk(x); ok {g.Neighbors = append(g.Neighbors, gnode{Name: xg.Name})} else if slot == "Radix" {if t := other(x); t != "" {g.Neighbors = append(g.Neighbors, gnode{Name: x, Theme: t})}}}}
		out = append(out, g)}; return out}
alias, links, _ := q.nexusData(name)
if d, i := q.inclLists(name); len(d)+len(i) > 0 {links["Transcl"] = [2][]string{d, i}}
center, _, _ := mk(name)
if sys {center = gnode{Name: disp.ConceptName(path, ""), Color: setting(path, "Color")}; if q.iconFile(name, true) != "" {center.Icon = "/api/icon?sys=1&name=" + name}}
center.Neighbors = resolve(alias, "", false)
spec := map[string]string{"nw": "Radix", "wt": "Attrib", "sw": "Taxon", "nr": "Preposit"}
for a, k := range map[string]string{"nw": "N-west", "wt": "West", "sw": "S-west", "nr": "Nord"} {if t := graphType(setting(path, k)); t != "" {spec[a] = t}}
themes := strings.EqualFold(setting(path, "Nord"), "Themes")
if themes {spec["nr"] = "Themes"}
out := map[string]any{"found": true, "center": center, "codes": graphCodes, "graph": settingList(path, "Graph"), "list": settingList(path, "List"),
	"nwType": spec["nw"], "wtType": spec["wt"], "swType": spec["sw"], "nrType": spec["nr"]}
pair := map[string]string{"nw": "ne", "wt": "et", "sw": "se", "nr": "st"}
used := map[string]bool{}
for a, t := range spec {if t == "Themes" {continue}; s := links[t]; out[a], out[pair[a]] = resolve(s[1], t, false), resolve(s[0], t, true); used[t] = true}
if themes {out["nr"], out["st"] = q.themeNodes(path)}
var extra []map[string]any
for _, t := range graphTypes {
	if used[t] {continue}
	s := links[t]
	d, i := resolve(s[0], t, true), resolve(s[1], t, false)
	if len(d)+len(i) > 0 {extra = append(extra, map[string]any{"type": t, "direct": d, "inverse": i})}}
out["extra"] = extra
if p := q.conceptPath(name); strings.HasPrefix(p, filepath.Join(q.dir, "lexic", "radix")) {out["dialects"] = q.dialects(p)}; return out }
```
[[ConceptIndex]] [[ConceptName]] [[ConceptPath]] [[Dialects]] [[Gnode]] [[GraphCodes]] [[GraphType]] [[GraphTypes]] [[IconFile]] [[InclLists]] [[InvOf]] [[Medium]] [[NexusData]] [[PathOf]] [[ReadLink]] [[SameTerm]] [[Setting]] [[SettingList]] [[ThemaRoot]] [[ThemeNodes]] [[Themes]]