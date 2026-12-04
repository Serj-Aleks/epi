```
// recur: «recur { … }» — запись opRecur; запись не по форме — не распознано
func (in *Interp) recur(n *prepNode, env *Env, out *format.Value) (bool, error) {
if n.rec == nil {n.rec = in.recurOf(n.s)}
rn, ok := n.rec.(*recurNode)
if !ok {return in.nodEval(n.rec, env, out)}
in.push(opRecur, env).rn = rn; return true, nil }
```
[[Env]] [[Interp]] [[NodEval]] [[OpBlock]] [[PrepNode]] [[Push]] [[RecurNode]] [[RecurOf]] [[Value]]
