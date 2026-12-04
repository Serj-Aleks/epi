```
// order: «L order Фрейм» — список L, упорядоченный фреймом сравнения с двумя ролями In: @true — первый раньше второго;
// порядок равных сохраняется (слияние снизу вверх, sortSt); фрейм дал не флаг — не распознано; запись opOrder
func (in *Interp) order(n *prepNode, env *Env, out *format.Value) (bool, error) {
s := n.s
*out = none
if s.prefix != nil || s.op == nil || len(s.b) != 1 || s.b[0].Kind != format.Term {in.unknown(s.toks(), "— order: пишется «Список order Фрейм»"); return false, nil}
name := s.b[0].Text
fb, _ := env.findFrame(name)
if fb == nil || len(roleNames(fb, "In")) != 2 {in.unknown(s.toks(), "— order: «"+name+"» — нужен фрейм сравнения с двумя ролями In"); return false, nil}
k := in.push(opOrder, env)
k.pn, k.aux = n, &sortSt{name: name, fb: fb}; return true, nil }
```
[[Env]] [[FindFrame]] [[Interp]] [[Kind]] [[None]] [[OpBlock]] [[PrepNode]] [[Push]] [[RoleNames]] [[SortSt]] [[Toks]] [[Unknown]] [[Value]]
