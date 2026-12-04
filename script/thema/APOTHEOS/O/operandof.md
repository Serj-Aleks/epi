```
// operandOf: операнд — ( ) вычисляется, [ ] правым слотом — блок в своём контексте, иначе данные; терм — аппликация, :терм — значение имени, поле — параметр; 'терм — не распознано (терм как значение — строкой)
func (in *Interp) operandOf(a []format.Value, right bool) nodus {
switch v := a[0]; v.Kind {
case format.Expr: return &exprNode{b: in.blockOf(v.Items)}
case format.Array:
	if right {return &exprNode{b: in.blockOf(v.Items), arr: true}}; return litNode{v}
case format.LitTerm: return &failNode{a: a, why: fmt.Sprintf("— терм как значение пишется строкой: \"%s\"", v.Text[1:])}
case format.GetTerm: return &getNode{a: a}
case format.Term: return &applyNode{a: a, key: format.Key(v.Text)}
case format.Field:
	f, p, ok := splitField(v.Text)
	if !ok {return &failNode{a: a, why: "— параметр пишется «Фрейм.Параметр», оба с прописной буквы"}}
	return &paramNode{a: a, frame: f, param: p, fk: format.Key(f), pk: format.Key(p)}
default: return litNode{v}} }
```
[[ApplyNode]] [[BlockOf]] [[ExprNode]] [[FailNode]] [[GetNode]] [[Interp]] [[Key]] [[Kind]] [[LitNode]] [[Nodus]] [[ParamNode]] [[SplitField]] [[Value]]
