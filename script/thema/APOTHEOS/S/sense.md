```
// sense: смысл распознанного предложения — вопросы ✓/✕: атрибут (Объект.Атрибут → связь Attrib), определение
// (Объект : … → json объекта), ситуация (Объект препозиция Объект → json левого объекта); с ?словом — без вопросов
func (q *Medium) sense(seg []format.Value) {
obj := func(v format.Value) bool {return (v.Kind == format.Term || v.Kind == format.Field) && !format.IsPrepTerm(v.Text)}
for _, v := range seg {if strings.HasPrefix(v.Text, "?") {return}}
for _, v := range seg {
	if v.Kind != format.Field || !obj(v) {continue}
	ps := strings.Split(v.Text, ".")
	old := disp.ReadLink(q.conceptFile(ps[0]), "Attrib")
	var add []string
	for _, a := range ps[1:] {if !format.Has(old, a) && !format.Has(add, a) {add = append(add, a)}}
	if len(add) == 0 || !q.in.Ask("записать атрибут: "+ps[0]+".Attrib : [ "+strings.Join(append(old, add...), " ")+" ] ?") {continue}
	var vs []format.Value
	for _, a := range append(old, add...) {vs = append(vs, format.Value{Kind: format.Term, Text: a})}
	root, _ := q.linkRoot("Attrib")
	if q.writeLink(ps[0], "Attrib", []format.Value{{Kind: format.Array, Items: vs}}, root, false) == nil {q.indexConcepts()}}
if len(seg) > 2 && obj(seg[0]) && seg[1].Kind == format.Op && seg[1].Text == ":" {
	x, r := strings.Split(seg[0].Text, ".")[0], format.Canon(seg[2:])
	if q.in.Ask("записать определение: "+x+" : "+r+" — в "+x+" ?") {q.define(x, r)}; return}
if len(seg) == 3 && obj(seg[0]) && obj(seg[2]) && seg[1].Kind == format.Term && format.IsPrepTerm(seg[1].Text) {
	x := strings.Split(seg[0].Text, ".")[0]
	if q.in.Ask("записать ситуацию: "+seg[0].Text+" "+seg[1].Text+" "+seg[2].Text+" — в "+x+" ?") {q.situation(x, seg[0].Text, seg[1].Text, seg[2].Text)}} }
```
[[Canon]] [[ConceptFile]] [[Define]] [[Has]] [[IndexConcepts]] [[IsPrepTerm]] [[Kind]] [[LinkRoot]] [[Medium]] [[ReadLink]] [[Situation]] [[Value]] [[WriteLink]]