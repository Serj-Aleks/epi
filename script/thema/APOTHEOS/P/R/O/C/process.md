```
// process: ситуации процесса — модели «номер / объект препозиция объект» концепта и концептов I-process (SitusRows), по номеру — системный фрейм Prcdnt;
// строка — номер, три имени, есть ли концепт, его синонимы
func (q *Medium) process(name string) []map[string]any {
p := q.cidx[strings.ToLower(name)]
out := []map[string]any{}
if p == "" || setting(p, "Process") == "" && len(settingList(p, "Process")) == 0 {return out}
paths := []string{p}
for _, n := range settingList(p, "I-process") {if x := q.cidx[strings.ToLower(n)]; x != "" {paths = append(paths, x)}}
cell := func(n string) map[string]any {
	c := map[string]any{"name": n, "exists": false}
	if x := q.conceptPath(n); x != "" {
		c["name"], c["exists"] = disp.ConceptName(x, ""), true
		as := disp.ReadLink(x, "Alias")
		var ok []string
		for _, a := range as {if y := q.conceptPath(a); y != "" {ok = append(ok, disp.ConceptName(y, ""))}}
		c["alias"] = ok}; return c}
rows := format.Value{Kind: format.Array, Items: []format.Value{}}
for _, cp := range paths {
	ms, _, err := readModelsAt(cp)
	if err != nil {continue}
	for _, r := range disp.SitusRows(ms) {rows.Items = append(rows.Items, strList(r[:]))}}
v, err := q.core.Invoke("Prcdnt", []format.Value{rows}, q.cenv)
if err != nil {log.Printf("Prcdnt: %v", err); return out}
for _, r := range v.Items {if len(r.Items) == 4 {out = append(out, map[string]any{"key": r.Items[0].Text, "a": cell(r.Items[1].Text), "p": cell(r.Items[2].Text), "b": cell(r.Items[3].Text)})}}; return out }
```
[[ConceptName]] [[ConceptPath]] [[Invoke]] [[Kind]] [[Medium]] [[ReadLink]] [[ReadModelsAt]] [[Setting]] [[SettingList]] [[SitusRows]] [[StrList]] [[Value]]