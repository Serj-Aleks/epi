```
// defOf: узел определения; «Фрейм.Параметр : …» — field, now: ( … ) вычисляется сейчас, иначе связывается без вычисления; другое определение — defName
func (in *Interp) defOf(s *slot) *defNode {
if s.val == nil {d := *s; d.def = nil; s.val = d.toks()}
d := &defNode{s: s}
if s.prepDef || s.def.Kind != format.Field {return d}
f, p, ok := splitField(s.def.Text)
if !ok {return d}
d.field, d.frame, d.param, d.fk, d.pk = true, f, p, format.Key(f), format.Key(p)
if len(s.val) == 1 && s.val[0].Kind == format.Expr {d.now = in.blockOf(s.val[0].Items)}; return d }
```
[[BlockOf]] [[DefNode]] [[Interp]] [[Key]] [[Kind]] [[Slot]] [[SplitField]] [[Toks]]
