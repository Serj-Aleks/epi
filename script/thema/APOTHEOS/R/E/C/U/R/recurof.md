```
// recurOf: узел recur { In : … As : Фрейм.Параметр Corpus : [ … ] }; запись не по форме — не распознано
func (in *Interp) recurOf(s *slot) nodus {
if s.prefix == nil || s.op != nil || len(s.a) != 1 || s.a[0].Kind != format.Object {return &failNode{a: s.toks(), why: "— recur интерпретирует только «recur { In : … As : … Corpus : [ … ] }»"}}
var src, as, corpus []format.Value
for _, e := range s.a[0].Entries() {
	switch format.Key(e.Key.Text) {
	case "In": src = e.Value
	case "As": as = e.Value
	case "Corpus": corpus = e.Value}}
if src == nil || len(as) != 1 || as[0].Kind != format.Field || len(corpus) != 1 || corpus[0].Kind != format.Array {return &failNode{a: s.toks(), why: "— recur — нужны In, As (Фрейм.Параметр) и Corpus ([ … ])"}}
n := &recurNode{s: s, src: in.operandOf(src, false), as: defNode{s: &slot{def: &as[0]}}, body: in.blockOf(corpus[0].Items)}
if f, p, ok := splitField(as[0].Text); ok {n.as.field, n.as.frame, n.as.param, n.as.fk, n.as.pk = true, f, p, format.Key(f), format.Key(p)}; return n }
```
[[BlockOf]] [[DefNode]] [[Entries]] [[FailNode]] [[Interp]] [[Key]] [[Kind]] [[Nodus]] [[OperandOf]] [[RecurNode]] [[Slot]] [[SplitField]] [[Toks]] [[Value]]
