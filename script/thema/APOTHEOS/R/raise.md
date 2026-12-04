```
// raise: «mistk T» — запись opMistk: T вычисляется, затем ошибка с текстом T (строка)
func (in *Interp) raise(n *prepNode, env *Env, out *format.Value) (bool, error) {
if s := n.s; s.prefix == nil || s.op != nil {in.unknown(s.toks(), "— mistk пишется в начале: mistk \"что не так и что делать\""); *out = none; return false, nil}
in.push(opMistk, env).pn = n; return true, nil }
```
[[Env]] [[Interp]] [[None]] [[OpBlock]] [[PrepNode]] [[Push]] [[Toks]] [[Unknown]] [[Value]]
