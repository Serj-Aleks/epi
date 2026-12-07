```
// importz: import [ Тема Имя … ] — названные концепты, их синонимы, Taxon и Links (прямые
// и обратные — по указателю той темы) и ещё уровень связей; имеющиеся в теме пропускаются; файлы по тому же пути; ответ — число перенесённых
func (q *Medium) importz(arg format.Value) (format.Value, bool) {
if q.theme == "" || arg.Kind != format.Array || len(arg.Items) < 2 || arg.Items[0].Kind != format.Term {return format.Value{}, false}
src, ok := q.themeExists(arg.Items[0].Text)
if !ok {q.in.RawErr = fmt.Errorf("темы %s нет", arg.Items[0].Text); return format.Value{}, false}
if src == q.theme {q.in.RawErr = fmt.Errorf("%s — текущая тема", src); return format.Value{}, false}
sdir := filepath.Join(q.themaRoot(), src)
sidx := arca.ThemeIndex(sdir)
sinv := invIndex(sidx)
var got []string
seen := map[string]bool{}
add := func(n string) bool {k := strings.ToLower(n); if seen[k] || sidx[k] == "" {return false}; seen[k] = true; got = append(got, k); return true}
links := func(k string) {
	p := sidx[k]
	as := disp.ReadLink(p, "Alias")
	for _, a := range as {add(a)}
	for _, l := range []string{"Taxon", "Links"} {for _, n := range append(disp.ReadLink(p, l), sinv[l][k]...) {add(n)}}}
for _, v := range arg.Items[1:] {
	if v.Kind != format.Term {return format.Value{}, false}
	if sidx[strings.ToLower(v.Text)] == "" {q.in.RawErr = fmt.Errorf("концепта %s в теме %s нет", v.Text, src); return format.Value{}, false}
	if add(v.Text) {links(strings.ToLower(v.Text))}}
for _, k := range append([]string{}, got...) {links(k)}
var done [][2]string
for _, k := range got {
	if q.cidx[k] != "" {continue}
	rel, _ := filepath.Rel(sdir, sidx[k])
	dst := filepath.Join(q.themaDir(), rel)
	files := conceptFiles(sidx[k], dst)
	if arca.Exists(dst) {continue}
	for _, f := range files {if arca.Exists(f[1]) {continue}; arca.MkDir(filepath.Dir(f[1])); if err := arca.CopyFile(f[0], f[1]); err != nil {q.in.RawErr = err; return format.Value{}, false}}
	q.cidx[k] = dst
	done = append(done, [2]string{disp.ConceptName(dst, ""), dst})}
for _, d := range done {q.relink(d[0], d[1])}; return format.Value{Kind: format.Integer, Text: strconv.Itoa(len(done))}, true }
```
[[ConceptFiles]] [[ConceptName]] [[CopyFile]] [[Exists]] [[InvIndex]] [[Kind]] [[Medium]] [[MkDir]] [[ReadLink]] [[Relink]] [[ThemaDir]] [[ThemaRoot]] [[ThemeExists]] [[ThemeIndex]] [[Value]]
