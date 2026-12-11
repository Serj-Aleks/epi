```
// metrTrans: вход транслятора — тексты trans "…" из сеансов темы root (prtcl/seans-*.epi), разобранные нынешними словарями (classify);
// ответ — вызовов, токенов, покрытие; распознанное по классам; частые нераспознанные
func (q *Medium) metrTrans(root string) format.Value {
term := func(s string) format.Value {return format.Value{Kind: format.Term, Text: s}}
num := func(n int) format.Value {return format.Value{Kind: format.Integer, Text: strconv.Itoa(n)}}
list := func(vs ...format.Value) format.Value {return format.Value{Kind: format.Array, Items: vs}}
d := dicts{obj: conceptIndex(root)}
calls, all := 0, 0
cls, unk := map[string]int{}, map[string]int{}
es, _ := arca.Catalog(filepath.Join(root, "prtcl"))
for _, e := range es {
	if e.IsDir() || !strings.HasPrefix(e.Name(), "seans-") || !strings.HasSuffix(e.Name(), ".epi") {continue}
	b, err := arca.Read(filepath.Join(root, "prtcl", e.Name()))
	if err != nil {continue}
	for _, vs := range disp.EpiLines(b) {
		if len(vs) == 0 || vs[0].Kind != format.Array || len(vs[0].Items) != 2 || vs[0].Items[0].Text != "trans" || vs[0].Items[1].Kind != format.String {continue}
		calls++
		for _, w := range q.transTokens(vs[0].Items[1].Text) {
			if w == "." {continue}
			all++
			if c, _ := q.classify(w, d); c != "" {cls[c]++} else {unk[strings.ToLower(w)]++}}}}
hit := 0
for _, n := range cls {hit += n}
pct := 0
if all > 0 {pct = hit * 100 / all}
out := list(format.Value{Kind: format.String, Text: fmt.Sprintf("вызовов trans %d, токенов %d, покрытие %d %%", calls, all, pct)})
cl := list(term("распознано"))
for _, c := range []string{"thema", "preposit", "xdict", "defnt", "numer", "number"} {if cls[c] > 0 {cl.Items = append(cl.Items, list(term(c), num(cls[c])))}}
ks := make([]string, 0, len(unk))
for k := range unk {ks = append(ks, k)}
sort.Slice(ks, func(i, j int) bool {if unk[ks[i]] != unk[ks[j]] {return unk[ks[i]] > unk[ks[j]]}; return ks[i] < ks[j]})
un := list(term("нераспознано"), num(len(ks)))
for i, k := range ks {if i == 30 {break}; un.Items = append(un.Items, list(format.Value{Kind: format.String, Text: k}, num(unk[k])))}
out.Items = append(out.Items, cl, un); return out }
```
[[Catalog]] [[Classify]] [[ConceptIndex]] [[Dicts]] [[EpiLines]] [[Kind]] [[Medium]] [[Read]] [[TransTokens]] [[Value]]
