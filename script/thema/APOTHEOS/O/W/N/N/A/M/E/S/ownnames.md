```
// ownNames: имена своего фрейма — левые слоты-имена моделей, роли In и Conseq, имя из Ex, имена слева от «:» и значения As внутри слотов тела
func ownNames(ms []Model) map[string]bool {
own := map[string]bool{}
var scan func(vs []format.Value, obj bool)
scan = func(vs []format.Value, obj bool) {
	for i, v := range vs {
		next := i+1 < len(vs) && vs[i+1].Kind == format.Op && vs[i+1].Text == ":"
		if v.Kind == format.Term && next && !obj {own[format.Key(v.Text)] = true}
		if obj && v.Kind == format.Term && format.SameTerm(v.Text, "As") && i+2 < len(vs) && vs[i+2].Kind == format.Term {own[format.Key(vs[i+2].Text)] = true}
		if v.Kind == format.Array || v.Kind == format.Expr || v.Kind == format.Object {scan(v.Items, v.Kind == format.Object)}}}
for i := range ms {
	m := &ms[i]
	l, r, _ := m.slots()
	if isName(l) && l[0].Kind == format.Term {own[format.Key(l[0].Text)] = true}
	if format.SameTerm(m.L, "In") || format.SameTerm(m.L, "Conseq") || format.SameTerm(m.L, "Ex") {for _, n := range termNames(r) {own[format.Key(n)] = true}}
	if !format.SameTerm(m.L, CorpusKey) {scan(l, false); scan(r, false)}}; return own }
```
[[CorpusKey]] [[IsName]] [[Key]] [[Kind]] [[Model]] [[SameTerm]] [[Slots]] [[TermNames]] [[Value]]
