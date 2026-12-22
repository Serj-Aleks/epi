```
// viam: препозиция, определённая через объект-фрейм: «п { … }» — вызов с аргументами; у фрейма с ролями In — и «A п B», «п A»: значения по порядку ролей (opVia, viam); в Used — имя объект-фрейма;
// цепочка «п : [ … ]» — «A п B» и «п A», цели по порядку (zept)
func (in *Interp) viam(n *prepNode, frame *binding, env *Env, out *format.Value) (bool, error) {
s, ptok := n.s, n.ptok()
if n.zep && (s.prefix != nil && s.op != nil || len(s.a) == 1 && s.a[0].Kind == format.Object) {in.unknown(s.toks(), fmt.Sprintf("— «%s» — цепочка: запись «A %s B» и «%s A»", ptok.Text, ptok.Text, ptok.Text)); *out = none; return false, nil}
if n.zep {k := in.push(opVia, env); k.pn, k.fr, k.res, k.cnt = n, frame, format.Value{Kind: format.Array}, 0; return true, nil}
if s.prefix != nil && s.op == nil && len(s.a) == 1 && s.a[0].Kind == format.Object {in.pushCall(ptok.Text, frame, s.a[0], env); return true, nil}
if roleNames(frame, "In") == nil || (s.prefix != nil && s.op != nil) {in.unknown(s.toks(), fmt.Sprintf("— «%s» интерпретирует «%s { … }»; запись «A %s B» и «%s A» — у фрейма с ролями In", ptok.Text, ptok.Text, ptok.Text, ptok.Text)); *out = none; return false, nil}
k := in.push(opVia, env)
k.pn, k.fr, k.res = n, frame, format.Value{Kind: format.Array}; return true, nil }
```
[[Binding]] [[Env]] [[Interp]] [[Kind]] [[None]] [[OpBlock]] [[PrepNode]] [[Ptok]] [[Push]] [[PushCall]] [[RoleNames]] [[Toks]] [[Unknown]] [[Value]]
