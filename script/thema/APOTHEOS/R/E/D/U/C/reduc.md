```
// reduc: «reduc [ … ]» — список из значений элементов блока, каждый вычислен в контексте вызова (как reduce в Ребол) — запись opReduc
func (in *Interp) reduc(n *prepNode, env *Env, out *format.Value) (bool, error) {
if s := n.s; s.prefix == nil || s.op != nil || len(s.a) != 1 || s.a[0].Kind != format.Array {in.unknown(s.toks(), "— reduc пишется «reduc [ … ]»"); *out = none; return false, nil}
k := in.push(opReduc, env)
k.pn, k.res = n, format.Value{Kind: format.Array, Items: []format.Value{}}; return true, nil }
```
[[Env]] [[Interp]] [[Kind]] [[None]] [[OpBlock]] [[PrepNode]] [[Push]] [[Toks]] [[Unknown]] [[Value]]
