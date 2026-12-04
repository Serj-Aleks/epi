```
// ToModels: предикации тела прежней записи — модели тела (без индексов): «A -> B» — слева A (имя-флаг — «A = @true»), справа B (блок из одной предикации — она сама); «Имя : X» — слева имя, справа X;
// предикация без перехода и определения: последняя у фрейма без Ex — слева имя фрейма (значение фрейма), иначе — слева Z (действие, результат не нужен; как As : Z у recur);
// «Имя : предикация» без внешних скобок (живая формула) — не тело, а параметр фрейма (live); имена своего фрейма — короткие, внешние скобки слота — без них; ex — значение Ex фрейма
func ToModels(frame, ex string, preds []string) ([]Model, []Model, error) {
var out, live []Model
for n, p := range preds {
	vs, err := format.Parse(p)
	if err != nil {return nil, nil, err}
	k := -1
	for i, v := range vs {if v.Kind == format.Op && v.Text == "->" {k = i; break}}
	var l, r []format.Value
	switch {
	case k > 0:
		l, r = append([]format.Value{}, inner(vs[:k])...), inner(vs[k+1:])
		if isName(l) {l = append(l, format.Value{Kind: format.Op, Text: "="}, format.Value{Kind: format.Literal, Text: "@true"})}
		if len(r) == 1 && r[0].Kind == format.Array {if ps, err := Split(format.Canon(r[0].Items)); err == nil && len(ps) == 1 {r = r[0].Items}}
	case len(vs) > 3 && vs[1].Kind == format.Op && vs[1].Text == ":" && isName(vs[:1]):
		live = append(live, Model{L: format.Canon(unqualify(vs[:1], frame)), R: format.Canon(unqualify(vs[2:], frame))}); continue
	case len(vs) >= 2 && vs[1].Kind == format.Op && vs[1].Text == ":" && isName(vs[:1]): l, r = vs[:1], inner(vs[2:])
	case n == len(preds)-1 && ex == "": l, r = []format.Value{{Kind: format.Term, Text: frame}}, inner(vs)
	default: l, r = []format.Value{{Kind: format.Term, Text: "Z"}}, inner(vs)}
	out = append(out, Model{L: format.Canon(unqualify(l, frame)), R: format.Canon(unqualify(r, frame))})}; return out, live, nil }
```
[[Canon]] [[Inner]] [[IsName]] [[Kind]] [[Model]] [[Parse]] [[Split]] [[Unqualify]] [[Value]]
