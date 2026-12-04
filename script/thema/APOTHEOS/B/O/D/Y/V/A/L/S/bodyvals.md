```
// bodyVals: тело фрейма — предикации для интерпретатора по списку Corpus: слева имя — «Фрейм.Имя : ( правый )», слева предикация — «( левый ) -> правый»;
// слева имя самого фрейма, а Ex — не оно, — значение фрейма (правый слот как есть)
func bodyVals(frame string, ms []Model, own map[string]bool) ([][]format.Value, error) {
body, cm := CorpusOf(ms)
if cm == nil {return nil, nil}
ex := ""
for _, m := range ms {if format.SameTerm(m.L, "Ex") {ex = m.R}}
bm := make([]*Model, len(body))
for i := range ms {if j, ok := body[ms[i].G]; ok {bm[j] = &ms[i]}}
var out [][]format.Value
for j, m := range bm {
	if m == nil {return nil, fmt.Errorf("%s.Corpus: нет модели %s", frame, strings.Fields(strings.Trim(cm.R, "[ ]"))[j])}
	l, r, err := m.slots()
	if err != nil {return nil, err}
	rq := qualify(r, own, frame, false)
	switch {
	case isName(l) && format.SameTerm(l[0].Text, frame) && !format.SameTerm(ex, frame): out = append(out, flat(rq))
	case isName(l):
		if len(rq) > 1 {rq = []format.Value{{Kind: format.Expr, Items: rq}}}
		out = append(out, flat(append(append(qualify(l, own, frame, false), format.Value{Kind: format.Op, Text: ":"}), rq...)))
	default: out = append(out, flat(append([]format.Value{{Kind: format.Expr, Items: qualify(l, own, frame, false)}, {Kind: format.Op, Text: "->"}}, rq...)))}}; return out, nil }
```
[[CorpusOf]] [[Flat]] [[IsName]] [[Kind]] [[Model]] [[Qualify]] [[SameTerm]] [[Slots]] [[Value]]
