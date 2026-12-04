```
// readOperand: операнд с позиции i — значение или «Терм { аргументы }»
func (r reader) readOperand(i int) ([]format.Value, int, bool) {
vs := r.vs
if i >= len(vs) || vs[i].Kind == format.Op || r.isPrep(i) || format.IsDef(vs, i) {return nil, i, false}
if vs[i].Kind == format.Term && i+1 < len(vs) && (vs[i+1].Kind == format.Object || vs[i+1].Kind == format.Array && upperFirst(vs[i].Text) == vs[i].Text) {return vs[i : i+2], i + 2, true}; return vs[i : i+1], i + 1, true }
```
[[Isdef]] [[Isprep]] [[Kind]] [[Reader]] [[Upperfirst]] [[Value]]