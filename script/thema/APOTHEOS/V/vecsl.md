```
// vecsl: «S vecsl [ P R ]» — все вхождения P заменить на R ($1 — группа); «S vecsl [ P Фрейм ]» — каждое вхождение заменить тем, что вернёт фрейм (роли In по порядку — вхождение и группы); запись opVecsl
func (in *Interp) vecsl(n *prepNode, env *Env, out *format.Value) (bool, error) {
if s := n.s; s.prefix != nil || s.op == nil {in.unknown(s.toks(), "— vecsl: пишется «Строка vecsl [ Шаблон Замена ]»"); *out = none; return false, nil}
in.push(opVecsl, env).pn = n; return true, nil }
```
[[Env]] [[Interp]] [[None]] [[OpBlock]] [[PrepNode]] [[Push]] [[Toks]] [[Unknown]] [[Value]]
