```
// syncAlias: группа синонимов — правило (кто входит в группу, кто выбывает, у каждого в Alias все остальные) — системный фрейм Synom;
// ему — имена как набраны: концепт ли (имя файла) и его Alias, на два шага синонимов; запись — здесь, контекст участников заново, у frame его задаёт текущая предикация
func (q *Medium) syncAlias(frame string, old, now []string) error {
exist := q.conceptPath
f := disp.ConceptName(q.conceptFile(frame), "")
seen, rows := map[string]bool{}, format.Value{Kind: format.Array, Items: []format.Value{}}
var row func(n string, deep int)
row = func(n string, deep int) {
	if seen[n] {return}
	seen[n] = true
	c, as := format.Value{Kind: format.Literal, Text: "@none"}, []string(nil)
	if p := exist(n); p != "" {c = format.Value{Kind: format.String, Text: disp.ConceptName(p, "")}; as = disp.ReadLink(p, "Alias")}
	rows.Items = append(rows.Items, format.Value{Kind: format.Array, Items: []format.Value{{Kind: format.String, Text: n}, c, strList(as)}})
	if deep > 0 {for _, a := range as {row(a, deep-1)}}}
for _, n := range append(append([]string{f}, old...), now...) {row(n, 2)}
v, err := q.core.Invoke("Synom", []format.Value{{Kind: format.String, Text: f}, strList(old), strList(now), rows}, q.cenv)
if err != nil {return err}
put := func(n string, as []string) error {
	v := listBlock(as)
	if err := q.writeParam(exist(n), "Alias", []format.Value{v}); err != nil || format.SameTerm(n, frame) {return err}
	on := q.in.OnParam
	q.in.OnParam = nil
	defer func() {q.in.OnParam = on}()
	_, err := q.in.Run(n+".Alias : "+format.Canon([]format.Value{v}), q.env); return err}
for _, x := range v.Items {
	if len(x.Items) != 2 {continue}
	var as []string
	for _, y := range x.Items[1].Items {as = append(as, y.Text)}
	if err := put(x.Items[0].Text, as); err != nil {return err}}; return nil }
```
[[Canon]] [[ConceptFile]] [[ConceptName]] [[ConceptPath]] [[Invoke]] [[Kind]] [[ListBlock]] [[Medium]] [[ReadLink]] [[Run]] [[SameTerm]] [[StrList]] [[Value]] [[WriteParam]]