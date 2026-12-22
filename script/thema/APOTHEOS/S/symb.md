```
// symb: символ препозиции (определения раскрыты) или фрейм-интерпретатор; цепочка — её связь и n.zep; интерпретатор символа запомнен
func (n *prepNode) symb(in *Interp, env *Env) (string, *binding) {
sym, frame := n.sym, (*binding)(nil)
n.zep = false
if !n.fixed {if b := lookup(&n.l, n.key, env); b != nil {sym, frame, n.zep = resolve(*n.ptok(), env)}}
if frame != nil {return sym, frame}
if n.kn != len(in.Frames) || n.ksym != sym {
	n.kc = in.prepAll(sym)
	n.kn, n.ksym, n.raw = len(in.Frames), sym, in.Raw[sym] != nil
	switch sym {
	case "recur": n.spec = (*Interp).recur
	case "rescr": n.spec = (*Interp).rescr
	case "reduc": n.spec = (*Interp).reduc
	case "order": n.spec = (*Interp).order
	case "vecsl": n.spec = (*Interp).vecsl
	case "mistk": n.spec = (*Interp).raise
	case "fixer": n.spec = (*Interp).fixer
	default: n.spec = nil}}; return sym, nil }
```
[[Binding]] [[Env]] [[Fixer]] [[Interp]] [[Lookup]] [[Order]] [[PrepAll]] [[PrepNode]] [[Ptok]] [[Raise]] [[Recur]] [[Reduc]] [[Rescr]] [[Resolve]] [[Vecsl]]
