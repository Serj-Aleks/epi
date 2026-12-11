```
// metrNexus: структурная матрица «концепт × (ось, значение)» по осям графа (graphTypes; прямые списки, Transcl — вычисленный);
// тема (one пусто) — по оси: концептов со значениями, разных значений, частые значения; концепт one — похожие концепты темы:
// доля общих пар среди всех пар обоих (Шрейдер — сходство относительно основания) и общих по каждой оси
func (q *Medium) metrNexus(root, one string) format.Value {
term := func(s string) format.Value {return format.Value{Kind: format.Term, Text: s}}
num := func(n int) format.Value {return format.Value{Kind: format.Integer, Text: strconv.Itoa(n)}}
list := func(vs ...format.Value) format.Value {return format.Value{Kind: format.Array, Items: vs}}
pairs, show := map[string]map[string]bool{}, map[string]string{}
var cs []string
arca.Walk(root, func(p string, d os.DirEntry, err error) error {
	if err != nil {return nil}
	if d.IsDir() && d.Name() == "prtcl" {return filepath.SkipDir}
	if d.IsDir() || !strings.HasSuffix(p, ".uic") {return nil}
	ps := map[string]bool{}
	for _, ax := range graphTypes {
		vs := q.transcl(p)
		if ax != "Transcl" {vs = disp.ReadLink(p, ax)}
		for _, v := range vs {k := ax + "\x00" + strings.ToLower(v); ps[k] = true; if show[k] == "" {show[k] = v}}}
	pairs[p] = ps; cs = append(cs, p); return nil})
sort.Strings(cs)
if one == "" {
	out := list(format.Value{Kind: format.String, Text: fmt.Sprintf("концептов %d", len(cs))})
	for _, ax := range graphTypes {
		has, fr := 0, map[string]int{}
		for _, p := range cs {
			got := false
			for k := range pairs[p] {if strings.HasPrefix(k, ax+"\x00") {fr[k]++; got = true}}
			if got {has++}}
		ks := make([]string, 0, len(fr))
		for k := range fr {ks = append(ks, k)}
		sort.Slice(ks, func(i, j int) bool {if fr[ks[i]] != fr[ks[j]] {return fr[ks[i]] > fr[ks[j]]}; return ks[i] < ks[j]})
		row := list(term(ax), num(has), num(len(ks)))
		for i, k := range ks {if i == 10 {break}; row.Items = append(row.Items, list(term(show[k]), num(fr[k])))}
		out.Items = append(out.Items, row)}; return out}
me := pairs[one]
var ss []nexusSim
for _, p := range cs {
	if p == one {continue}
	n, by := 0, map[string]int{}
	for k := range me {if pairs[p][k] {n++; by[strings.SplitN(k, "\x00", 2)[0]]++}}
	if n == 0 {continue}
	ss = append(ss, nexusSim{p, n * 100 / (len(me) + len(pairs[p]) - n), n, by})}
sort.Slice(ss, func(i, j int) bool {if ss[i].pct != ss[j].pct {return ss[i].pct > ss[j].pct}; return ss[i].n > ss[j].n})
out := list(format.Value{Kind: format.String, Text: fmt.Sprintf("%s: пар %d, похожих %d", disp.ConceptName(one, ""), len(me), len(ss))})
for i, s := range ss {
	if i == 20 {break}
	row := list(term(disp.ConceptName(s.p, "")), format.Value{Kind: format.String, Text: fmt.Sprintf("%d %%", s.pct)})
	for _, ax := range graphTypes {if s.by[ax] > 0 {row.Items = append(row.Items, list(term(ax), num(s.by[ax])))}}
	out.Items = append(out.Items, row)}; return out }
```
[[ConceptName]] [[Graphtypes]] [[Kind]] [[Medium]] [[NexusSim]] [[ReadLink]] [[Transcl]] [[Value]] [[Walk]]
