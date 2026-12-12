```
// metrSeans: переходы в сеансах темы root (prtcl/seans-*.epi, каждый сеанс отдельно) — между типами соседних предикаций (seansType);
// ответ — сеансов, предикаций, переходов; типы по частоте; переходы «тип → тип» со счётом и долей среди переходов из того же типа (P(следующий | предыдущий))
func (q *Medium) metrSeans(root string) format.Value {
term := func(s string) format.Value {return format.Value{Kind: format.Term, Text: s}}
num := func(n int) format.Value {return format.Value{Kind: format.Integer, Text: strconv.Itoa(n)}}
list := func(vs ...format.Value) format.Value {return format.Value{Kind: format.Array, Items: vs}}
types, from, pair := map[string]int{}, map[string]int{}, map[[2]string]int{}
ss, preds := 0, 0
es, _ := arca.Catalog(filepath.Join(root, "prtcl"))
for _, e := range es {
	if e.IsDir() || !strings.HasPrefix(e.Name(), "seans-") || !strings.HasSuffix(e.Name(), ".epi") {continue}
	b, err := arca.Read(filepath.Join(root, "prtcl", e.Name()))
	if err != nil {continue}
	ss++
	prev := ""
	for _, vs := range disp.EpiLines(b) {
		if len(vs) == 0 {continue}
		t := seansType(vs[0])
		preds++; types[t]++
		if prev != "" {from[prev]++; pair[[2]string{prev, t}]++}
		prev = t}}
tk := make([]string, 0, len(types))
for t := range types {tk = append(tk, t)}
sort.Slice(tk, func(i, j int) bool {if types[tk[i]] != types[tk[j]] {return types[tk[i]] > types[tk[j]]}; return tk[i] < tk[j]})
tv := list(term("типы"))
for i, t := range tk {if i == 20 {break}; tv.Items = append(tv.Items, list(term(t), num(types[t])))}
pk := make([][2]string, 0, len(pair))
n := 0
for p, c := range pair {pk = append(pk, p); n += c}
sort.Slice(pk, func(i, j int) bool {if pair[pk[i]] != pair[pk[j]] {return pair[pk[i]] > pair[pk[j]]}; return pk[i][0]+pk[i][1] < pk[j][0]+pk[j][1]})
pv := list(term("переходы"))
for i, p := range pk {if i == 30 {break}; pv.Items = append(pv.Items, list(term(p[0]), term(p[1]), num(pair[p]), format.Value{Kind: format.String, Text: fmt.Sprintf("%d %%", pair[p]*100/from[p[0]])}))}
return list(format.Value{Kind: format.String, Text: fmt.Sprintf("сеансов %d, предикаций %d, переходов %d", ss, preds, n)}, tv, pv) }
```
[[Catalog]] [[EpiLines]] [[Kind]] [[Medium]] [[Read]] [[SeansType]] [[Value]]
