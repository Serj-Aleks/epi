```
// nodEval: узел — значение сразу в out (false) или запись в ks (true; значение придёт в out, когда запись выполнится):
// ( ) — блок сейчас, [ ] правым слотом — в своём контексте; параметр — готовое значение тем же шагом, живая формула — её узлами;
// аппликация: фрейм с телом — вызов (в Used — имя), фрейм без тела — блок параметров, иначе модель «имя -> предикация»;
// определение параметра — store (( ) — сейчас), другое — defCheck и defBind; препозиция — kern, фрейм-интерпретатор (opVia, viam), своя запись (spec) или Raw
func (in *Interp) nodEval(n nodus, env *Env, out *format.Value) (bool, error) {
switch n := n.(type) {
case litNode: *out = n.v; return false, nil
case *exprNode:
	if n.arr {env = NewEnv(env)}
	in.pushBlock(n.b, env); return true, nil
case *paramNode:
	fb := lookup(&n.l, n.fk, env)
	if fb == nil {fb, _ = env.findFrame(n.frame)}
	if fb == nil {in.unknown(n.a, fmt.Sprintf("— фрейм «%s» не определён", n.frame)); *out = none; return false, nil}
	ps := fb.params
	if ps != n.ps && ps != nil {if i, ok := ps.idx[n.pk]; ok {n.ps, n.i = ps, i}}
	if ps == nil || ps != n.ps || n.i >= len(ps.cells) || ps.cells[n.i] == nil {in.unknown(n.a, fmt.Sprintf("— у фрейма «%s» нет параметра «%s»", n.frame, n.param)); *out = none; return false, nil}
	pb := ps.cells[n.i]
	if len(pb.pred) == 1 && datum(pb.pred[0]) {*out = pb.pred[0]; return false, in.step()}
	if &pb.pred[0] != n.lp || len(pb.pred) != n.ln {n.lp, n.ln, n.lb = &pb.pred[0], len(pb.pred), in.blockOf(pb.pred)}
	in.pushBlock(n.lb, pb.env); return true, nil
case *prepNode:
	sym, frame := n.symb(in, env)
	switch {
	case frame != nil: return in.viam(n, frame, env, out)
	case n.spec != nil: return n.spec(in, n, env, out)
	case n.raw: v, err := in.rawPrep(n, sym); *out = v; return false, err}
	k := in.push(opPrep, env)
	k.pn, k.fr = n, nil; return true, nil
case *defNode:
	*out = none
	if !n.field {
		if !in.defCheck(n.s, env) {return false, nil}
		return false, in.defBind(n.s, n.s.val, env)}
	if n.now == nil {return false, in.store(n, none, n.s.val, env)}
	in.push(opDef, env).dn = n; return true, nil
case *applyNode:
	name := n.a[0].Text
	b := lookup(&n.l, n.key, env)
	if b == nil {b, _ = env.findFrame(name)}
	if b == nil {in.unknown(n.a, "— имя не определено"); *out = none; return false, nil}
	if len(b.pred) == 1 && b.pred[0].Kind == format.Array {
		in.useName(name)
		args := format.Value{Kind: format.Object}
		if len(n.a) == 2 {args = n.a[1]}
		in.pushCall(name, b, args, env); return true, nil}
	if len(b.pred) == 0 {*out = frameValue(b); return false, nil}
	if len(n.a) == 2 {in.unknown(n.a, "— «"+name+"» не фрейм"); *out = none; return false, nil}
	return in.evalVals(b.pred, b.env, out)
case *getNode:
	b, _ := env.find(n.a[0].Text[1:])
	if b == nil || len(b.pred) != 1 {in.unknown(n.a, "— имя не определено"); *out = none; return false, nil}
	*out = b.pred[0]; return false, nil
case *failNode: in.unknown(n.a, n.why); *out = none; return false, nil}
panic(fmt.Sprintf("nodEval: узел %T", n)) }
```
[[ApplyNode]] [[BlockOf]] [[Datum]] [[DefBind]] [[DefCheck]] [[DefNode]] [[Env]] [[EvalVals]] [[ExprNode]] [[FailNode]] [[Find]] [[FindFrame]] [[FrameValue]] [[GetNode]] [[Interp]] [[Kind]] [[LitNode]] [[Lookup]] [[NewEnv]] [[Nodus]] [[None]] [[OpBlock]] [[ParamNode]] [[PrepNode]] [[Push]] [[PushBlock]] [[PushCall]] [[RawPrep]] [[Step]] [[Store]] [[Symb]] [[Unknown]] [[UseName]] [[Value]] [[Viam]]
