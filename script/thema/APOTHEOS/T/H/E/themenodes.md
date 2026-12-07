```
// themeNodes: темы на оси север–юг — север: слово названия совпадает со словом имени концепта
// юг: в теме концепты с совпадающими именами (соседи темы); глубина Deep (3), своя тема — нет
func (q *Medium) themeNodes(path string) ([]gnode, []gnode) {
deep := 3
if d, err := strconv.Atoi(setting(path, "Deep")); err == nil && d > 0 {deep = d}
me := q.nameTokens(path)
ts, _ := q.themes()
north, south := []gnode{}, []gnode{}
for _, t := range ts {
	if t == q.theme {continue}
	icon := ""
	if q.themeIcon(t) != "" {icon = "/api/themeicon?name=" + t}
	if q.overlap(format.Value{Kind: format.Array, Items: []format.Value{q.tokens(t)}}, me, deep) {north = append(north, gnode{Name: t, Icon: icon, Type: "theme"})}
	var hits []gnode
	for _, p := range arca.ThemeIndex(filepath.Join(q.themaRoot(), t)) {if q.overlap(q.nameTokens(p), me, deep) {hits = append(hits, gnode{Name: disp.ConceptName(p, ""), Theme: t})}}
	sort.Slice(hits, func(i, j int) bool {return q.aLess(hits[i].Name, hits[j].Name)})
	if len(hits) > 0 {south = append(south, gnode{Name: t, Icon: icon, Type: "theme", Neighbors: hits})}}; return north, south }
```
[[ALess]] [[ConceptName]] [[Gnode]] [[Kind]] [[Medium]] [[Nametokens]] [[Overlap]] [[Setting]] [[ThemaRoot]] [[ThemeIcon]] [[ThemeIndex]] [[Themes]] [[Tokens]] [[Value]]
