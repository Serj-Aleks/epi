```
// metrCollis: metr Collis — коллизии имён по всей системе: темы, sdict, корни lexic/radix, препозиции (алиасы lexic/preposit и интерпретаторы);
// группы (имя — в одной, по старшинству): препозиция — имя совпало с препозицией; регистр — имена, разные только регистром; места — одно имя в нескольких местах;
// алиас — Alias концепта совпал с именем другого; фрейм sdict с Prepos — имя строчными, как препозиция; сам он — не коллизия своей препозиции
func (q *Medium) metrCollis() format.Value {
type hit struct{name, place string}
names, prep := map[string][]hit{}, map[string]string{}
add := func(n, place string) {k := strings.ToLower(n); for _, h := range names[k] {if h.name == n && h.place == place {return}}; names[k] = append(names[k], hit{n, place})}
ts, _ := q.themes()
var al [][3]string
for _, t := range ts {
	for _, p := range arca.ThemeIndex(filepath.Join(q.themaRoot(), t)) {
		n := disp.ConceptName(p, "")
		add(n, t)
		for _, a := range disp.ReadLink(p, "Alias") {al = append(al, [3]string{a, n, t})}}}
arca.Walk(filepath.Join(q.dir, "sdict"), func(p string, d os.DirEntry, err error) error {
	if err != nil || d.IsDir() || !strings.HasSuffix(p, ".uic") {return nil}
	if len(disp.ReadLink(p, "Prepos")) > 0 {add(strings.TrimSuffix(d.Name(), ".uic"), "sdict")} else {add(q.sdictName(p), "sdict")}; return nil})
arca.Walk(filepath.Join(q.dir, "lexic", "radix"), func(p string, d os.DirEntry, err error) error {if err == nil && !d.IsDir() && strings.HasSuffix(p, ".uic") {add(disp.ConceptName(p, ""), "radix")}; return nil})
arca.Walk(filepath.Join(q.dir, "lexic", "preposit"), func(p string, d os.DirEntry, err error) error {if err == nil && !d.IsDir() && strings.HasSuffix(p, ".epi") {prep[strings.ToLower(strings.TrimSuffix(d.Name(), ".epi"))] = "lexic"}; return nil})
for _, f := range q.in.Frames {for k := range f.Kernel {prep[strings.ToLower(k)] = f.Name}}
for k := range q.in.Raw {prep[strings.ToLower(k)] = "infra"}
term := func(s string) format.Value {return format.Value{Kind: format.Term, Text: s}}
list := func(vs ...format.Value) format.Value {return format.Value{Kind: format.Array, Items: vs}}
group := func(name string) format.Value {return list(term(name))}
places, cases, alias, preps := group("места"), group("регистр"), group("алиас"), group("препозиция")
ks := make([]string, 0, len(names))
for k := range names {ks = append(ks, k)}
sort.Strings(ks)
total := 0
for _, k := range ks {
	hs := names[k]
	where := list()
	same := true
	for _, h := range hs {where.Items = append(where.Items, list(term(h.name), term(h.place))); if h.name != hs[0].name {same = false}}
	decl := 0
	for _, h := range hs {if h.place == "sdict" && h.name == k {decl++}}
	switch p, ok := prep[k]; {
	case ok && decl == len(hs):
	case ok: preps.Items = append(preps.Items, list(term(hs[0].name), where, list(term(k), term(p)))); total++
	case len(hs) > 1 && !same: cases.Items = append(cases.Items, list(term(hs[0].name), where)); total++
	case len(hs) > 1: places.Items = append(places.Items, list(term(hs[0].name), where)); total++}}
sort.Slice(al, func(i, j int) bool {return al[i][0] < al[j][0]})
for _, a := range al {
	for _, h := range names[strings.ToLower(a[0])] {
		if strings.EqualFold(h.name, a[1]) {continue}
		alias.Items = append(alias.Items, list(term(a[1]+".Alias"), term(a[0]), term(a[2]), list(term(h.name), term(h.place)))); total++}}
return list(format.Value{Kind: format.String, Text: fmt.Sprintf("коллизий %d", total)}, places, cases, alias, preps) }
```
[[ConceptName]] [[Kind]] [[Medium]] [[ReadLink]] [[Sdictname]] [[ThemaRoot]] [[ThemeIndex]] [[Themes]] [[Value]] [[Walk]]
