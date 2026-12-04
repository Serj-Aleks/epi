```
// Snap: снимок на вопросе — модели head, затем машина; только пока вопрос задаётся на границе записи (askAt) внешней машины, иначе false (вопрос внутри Go-кода); gx — гаусс-индекс номера n длиной w (Gindx)
func (in *Interp) Snap(root *Env, head []Model, gx func(n, w int) (string, error)) ([]Model, bool, error) {
if in.at == nil || in.nest != 1 || root.parent != nil {return nil, false, nil}
for _, p := range in.pends {if p.lvl != 1 {return nil, false, nil}}
w := &snapper{root: root, envs: map[*Env]int{}, binds: map[*binding]int{}, psets: map[*pset]int{}}
for _, b := range in.stack {w.bind(b)}
for i := range in.ks {
	k := &in.ks[i]
	w.env(k.env); w.env(k.inst); w.bind(k.fr)
	for _, o := range k.olds {w.bind(o)}
	if st, ok := k.aux.(*sortSt); ok && k.op == opOrder {w.bind(st.fb)}
	if st, ok := k.aux.(*vecslSt); ok && k.op == opVecsl && k.ph >= 3 {w.bind(st.fb)}}
pends := in.pends[in.atI:]
base := len(head) + 9
w.eo = base + len(pends) + len(in.ks)
w.bo = w.eo + len(w.el)
w.po = w.bo + len(w.bl)
n := w.po + len(w.pl)
wd, c := 3, 5832
for n > c {wd, c = wd+1, c*18}
for i := range n {g, err := gx(i, wd); if err != nil {return nil, false, err}; w.gidx = append(w.gidx, g)}
ms := append([]Model{}, head...)
at := base
list := func(from, cnt int) []format.Value {var vs []format.Value; for j := range cnt {vs = append(vs, vterm(w.gidx[from+j]))}; return vs}
var used, unk, stack []format.Value
for _, u := range in.Used {used = append(used, vstr(u))}
for _, u := range in.Unknown {unk = append(unk, vstr(u))}
for _, b := range in.stack {stack = append(stack, vterm(w.gidx[w.bo+w.binds[b]]))}
for _, p := range [][]format.Value{{vnum(in.steps)}, {vnum(in.allowed)}, {vnum(in.caveo)}, used, unk, aline([]format.Value{*in.at}, false), list(at, len(pends)), stack, list(at+len(pends), len(in.ks))} {
	ms = append(ms, Model{L: []string{"Steps", "Allowed", "Caveo", "Used", "Unknown", "Acc", "Pends", "Stack", "Ks"}[len(ms)-len(head)], R: format.Canon(p)})}
for _, p := range pends {
	var o []format.Value
	keyed(&o, "Q", vstr(p.Q)); keyed(&o, "Text", vstr(p.Text))
	if p.Limit {keyed(&o, "Limit", flag(true))}
	if p.N != 0 {keyed(&o, "N", vnum(p.N))}
	ms = append(ms, w.obj(snapPend, o))}
for i := range in.ks {ms = append(ms, w.kont(&in.ks[i]))}
for _, e := range w.el {
	var o, vars []format.Value
	w.ref(&o, "Parent", e.parent, nil)
	for _, k := range e.sorted() {b, _ := e.own(k); keyed(&vars, k, vterm(w.gidx[w.bo+w.binds[b]]))}
	keyed(&o, "Vars", format.Value{Kind: format.Object, Items: vars})
	ms = append(ms, w.obj(snapEnv, o))}
for _, b := range w.bl {
	var o []format.Value
	keyed(&o, "Pred", varr(b.pred))
	if len(b.pred) == 1 && &b.pred[0] == &b.one[0] {keyed(&o, "One", flag(true))}
	w.ref(&o, "Env", b.env, nil)
	if b.params != nil {keyed(&o, "Params", vterm(w.gidx[w.po+w.psets[b.params]]))}
	if b.depth != 0 {keyed(&o, "Depth", vnum(b.depth))}
	if b.kept {keyed(&o, "Kept", flag(true))}
	if b.solid {keyed(&o, "Solid", flag(true))}
	for _, k := range root.sorted() {if r, _ := root.own(k); r == b {keyed(&o, "Root", vterm(k))}}
	ms = append(ms, w.obj(snapBind, o))}
for _, p := range w.pl {
	var o []format.Value
	ks := make([]string, len(p.idx))
	for k, i := range p.idx {ks[i] = k}
	cs := []format.Value{}
	for _, c := range p.cells {cs = append(cs, w.bref(c))}
	keyed(&o, "Idx", strs(ks)); keyed(&o, "Cells", format.Value{Kind: format.Array, Items: cs})
	ms = append(ms, w.obj(snapPset, o))}
for i := range ms[len(head):] {ms[len(head)+i].G = w.gidx[len(head)+i]}
for i := range head {ms[i].G = w.gidx[i]}; return ms, true, nil }
```
[[Aline]] [[Bind]] [[Binding]] [[Bref]] [[Canon]] [[Env]] [[Flag]] [[Interp]] [[Keyed]] [[Kind]] [[Model]] [[Obj]] [[OpBlock]] [[Own]] [[Pset]] [[Ref]] [[SnapPend]] [[Snapper]] [[Snapper-env]] [[Snapper-kont]] [[Sorted]] [[SortSt]] [[Strs]] [[Value]] [[Varr]] [[VecslSt]] [[Vnum]] [[Vstr]] [[Vterm]]
