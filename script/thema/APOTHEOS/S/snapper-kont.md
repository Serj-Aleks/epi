```
// kont: запись стека — модель «операция { … }»; узел записи не пишется — он в слоте предикации записи-блока под ней (Block — сам блок)
func (w *snapper) kont(k *kont) Model {
var o []format.Value
if k.ph != 0 {keyed(&o, "Ph", vnum(int(k.ph)))}
if k.i != 0 {keyed(&o, "I", vnum(k.i))}
if k.cnt != 0 {keyed(&o, "Cnt", vnum(k.cnt))}
w.ref(&o, "Env", k.env, nil)
keyed(&o, "Res", aline([]format.Value{k.res}, false)...); keyed(&o, "Va", aline([]format.Value{k.va}, false)...)
switch k.op {
case opBlock: keyed(&o, "Block", varr(k.bn.vs))
case opVia: w.ref(&o, "Fr", nil, k.fr)
case opCall:
	w.ref(&o, "Fr", nil, k.fr); keyed(&o, "Name", vstr(k.name))
	if k.local {keyed(&o, "Local", flag(true))}
	if k.vacant {keyed(&o, "Vacant", flag(true))}
	if k.mark != 0 {keyed(&o, "Mark", vnum(k.mark))}
	w.ref(&o, "Inst", k.inst, nil)
	if len(k.bs) != 0 {keyed(&o, "NBs", vnum(len(k.bs)))}
	if k.keep != nil {keyed(&o, "Keep", strs(k.keep))}
	if k.olds != nil {var os []format.Value; for _, b := range k.olds {os = append(os, w.bref(b))}; keyed(&o, "Olds", format.Value{Kind: format.Array, Items: os})}
case opOrder:
	st := k.aux.(*sortSt)
	var s []format.Value
	keyed(&s, "Name", vstr(st.name)); w.ref(&s, "Fb", nil, st.fb); keyed(&s, "A", varr(st.a)); keyed(&s, "B", varr(st.b[:st.o]))
	for j, x := range []int{st.width, st.lo, st.mid, st.hi, st.i, st.j, st.o} {keyed(&s, []string{"Width", "Lo", "Mid", "Hi", "I", "J", "O"}[j], vnum(x))}
	if st.on {keyed(&s, "On", flag(true))}
	keyed(&o, "Sort", format.Value{Kind: format.Object, Items: s})
case opVecsl:
	if st, ok := k.aux.(*vecslSt); ok && k.ph >= 3 {
		var s, ix []format.Value
		keyed(&s, "Str", vstr(st.str)); keyed(&s, "Name", vstr(st.name)); keyed(&s, "Out", vstr(st.out.String())); w.ref(&s, "Fb", nil, st.fb)
		for _, g := range st.ix {var ns []format.Value; for _, x := range g {ns = append(ns, vnum(x))}; ix = append(ix, format.Value{Kind: format.Array, Items: ns})}
		keyed(&s, "Ix", format.Value{Kind: format.Array, Items: ix})
		for j, x := range []int{st.n, st.last, st.j} {keyed(&s, []string{"N", "Last", "J"}[j], vnum(x))}
		keyed(&o, "Vecsl", format.Value{Kind: format.Object, Items: s})}}
return w.obj(opNames[k.op], o) }
```
[[Aline]] [[Bref]] [[Flag]] [[Keyed]] [[Kind]] [[Kont]] [[Model]] [[Obj]] [[OpBlock]] [[OpNames]] [[Ref]] [[Snapper]] [[SortSt]] [[Strs]] [[Value]] [[Varr]] [[VecslSt]] [[Vnum]] [[Vstr]]