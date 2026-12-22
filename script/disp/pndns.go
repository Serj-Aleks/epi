// epi/script/disp/pndns.go
// pndns: снимок машины на вопросе (Snap) и продолжение после перезапуска (Restit, Contin) — фрейм моделей: параметры машины, вопросы, стек записей, контексты и связи, до которых он дотягивается;
// объект — модель «класс { Ключ : значение … }», ссылка — гаусс-индекс его модели (длина — по числу моделей, не меньше трёх); корневой контекст (тема) не пишется — Thema, связи в нём — по имени (Root)
package disp
import ("fmt"; "strconv"; "epi/script/format")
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
// obj: модель «класс { … }» (индекс — после обхода)
func (w *snapper) obj(kind string, o []format.Value) Model {
return Model{L: kind, R: format.Canon([]format.Value{{Kind: format.Object, Items: o}})} }
// ref: ссылка ключа k на контекст e или связь b — Thema, гаусс-индекс; нет — ключа нет
func (w *snapper) ref(o *[]format.Value, k string, e *Env, b *binding) {
switch {
case e == w.root && e != nil: keyed(o, k, vterm(snapRoot))
case e != nil: keyed(o, k, vterm(w.gidx[w.eo+w.envs[e]]))
case b != nil: keyed(o, k, w.bref(b))}}
// bref: ссылка на связь (нет — @none)
func (w *snapper) bref(b *binding) format.Value {
if b == nil {return none}; return vterm(w.gidx[w.bo+w.binds[b]]) }
// env: номер контекста в обходе (корень и нет — не номер)
func (w *snapper) env(e *Env) {
if e == nil || e == w.root {return}
if _, ok := w.envs[e]; ok {return}
w.envs[e] = -1
w.env(e.parent)
for _, k := range e.sorted() {b, _ := e.own(k); w.bind(b)}
w.envs[e], w.el = len(w.el), append(w.el, e)}
// bind: номер связи в обходе — с её контекстом и параметрами
func (w *snapper) bind(b *binding) {
if b == nil {return}
if _, ok := w.binds[b]; ok {return}
w.binds[b] = len(w.bl)
w.bl = append(w.bl, b)
w.env(b.env)
if p := b.params; p != nil {
	if _, ok := w.psets[p]; !ok {
		w.psets[p], w.pl = len(w.pl), append(w.pl, p)
		for _, c := range p.cells {w.bind(c)}}}}
// Restit: машина из снимка ms; root — корневой контекст темы, загруженной заново; вопрос, который задавался, — снова первым (Contin)
func (in *Interp) Restit(ms []Model, root *Env) error {
param := map[string][]format.Value{}
objs := map[string]map[string][]format.Value{}
kind := map[string]string{}
for i := range ms {
	m := &ms[i]
	_, r, err := m.slots()
	if err != nil {return fmt.Errorf("снимок: модель %s: %w", m.G, err)}
	if len(r) == 1 && r[0].Kind == format.Object && m.L != "Acc" {
		o := map[string][]format.Value{}
		for _, e := range r[0].Entries() {o[e.Key.Text] = e.Value}
		objs[m.G], kind[m.G] = o, m.L; continue}
	param[m.L] = r}
envs, binds, psets := map[string]*Env{}, map[string]*binding{}, map[string]*pset{}
for g, o := range objs {
	switch kind[g] {
	case snapEnv: envs[g] = &Env{}
	case snapPset: psets[g] = &pset{idx: map[string]int{}}
	case snapBind:
		if r := o["Root"]; len(r) == 1 {
			if b, ok := root.own(r[0].Text); ok {binds[g] = b; continue}
			binds[g] = &binding{}
			root.place(r[0].Text, binds[g]); continue}
		binds[g] = &binding{}}}
env := func(vs []format.Value) (*Env, error) {
	switch {
	case len(vs) == 0: return nil, nil
	case vs[0].Text == snapRoot: return root, nil}
	if e, ok := envs[vs[0].Text]; ok {return e, nil}; return nil, fmt.Errorf("снимок: нет контекста %s", format.Canon(vs))}
bind := func(vs []format.Value) (*binding, error) {
	if len(vs) == 0 || vs[0].Text == none.Text {return nil, nil}
	if b, ok := binds[vs[0].Text]; ok {return b, nil}; return nil, fmt.Errorf("снимок: нет связи %s", format.Canon(vs))}
for g, o := range objs {
	var err error
	switch kind[g] {
	case snapEnv:
		e := envs[g]
		if e.parent, err = env(o["Parent"]); err != nil {return err}
		if v := o["Vars"]; len(v) == 1 {for _, x := range v[0].Entries() {b, err := bind(x.Value); if err != nil {return err}; e.place(x.Key.Text, b)}}
	case snapBind:
		b := binds[g]
		b.pred, b.params, b.depth, b.kept, b.solid = items(o["Pred"]), nil, kint(o["Depth"]), kflag(o["Kept"]), kflag(o["Solid"])
		if b.env, err = env(o["Env"]); err != nil {return err}
		if kflag(o["One"]) && len(b.pred) == 1 {b.one[0] = b.pred[0]; b.pred = b.one[:]}
		if p := o["Params"]; len(p) == 1 {if b.params = psets[p[0].Text]; b.params == nil {return fmt.Errorf("снимок: нет параметров %s", p[0].Text)}}
	case snapPset:
		p := psets[g]
		for i, k := range items(o["Idx"]) {p.idx[k.Text] = i}
		for _, c := range items(o["Cells"]) {b, err := bind([]format.Value{c}); if err != nil {return err}; p.cells = append(p.cells, b)}}}
in.stack = in.stack[:0]
for _, c := range param["Stack"] {b, err := bind([]format.Value{c}); if err != nil {return err}; in.stack = append(in.stack, b)}
in.ks = in.ks[:0]
for i, kg := range param["Ks"] {
	o, op := objs[kg.Text], -1
	for j, n := range opNames {if n == kind[kg.Text] {op = j}}
	if o == nil || op < 0 {return fmt.Errorf("снимок: запись стека %s — нет такой", kg.Text)}
	k := in.push(uint8(op), nil)
	var err error
	if k.env, err = env(o["Env"]); err != nil {return err}
	k.ph, k.i, k.cnt = uint8(kint(o["Ph"])), kint(o["I"]), kint(o["Cnt"])
	if k.res, err = one(o["Res"]); err != nil {return err}
	if k.va, err = one(o["Va"]); err != nil {return err}
	if k.op == opBlock {k.bn = in.blockOf(items(o["Block"])); continue}
	if k.op == opCall {
		if k.fr, err = bind(o["Fr"]); err != nil {return err}
		if k.inst, err = env(o["Inst"]); err != nil {return err}
		k.vacant = kflag(o["Vacant"])
		k.name, k.local, k.mark, k.keep, k.olds, k.bs, k.es = ktext(o["Name"]), kflag(o["Local"]), kint(o["Mark"]), nil, nil, make([]binding, kint(o["NBs"])), k.va.Entries()
		for _, s := range items(o["Keep"]) {k.keep = append(k.keep, s.Text)}
		for _, x := range items(o["Olds"]) {b, err := bind([]format.Value{x}); if err != nil {return err}; k.olds = append(k.olds, b)}
		continue}
	node, err := in.slotAt(i)
	if err != nil {return err}
	if k.op == opDef {
		dn, ok := node.(*defNode)
		if !ok {return fmt.Errorf("снимок: запись %d — в слоте не определение", i)}
		k.dn = dn; continue}
	pn, ok := node.(*prepNode)
	if !ok {return fmt.Errorf("снимок: запись %d — в слоте не препозиция", i)}
	pn.symb(in, k.env)
	k.pn = pn
	switch k.op {
	case opVia: if k.fr, err = bind(o["Fr"]); err != nil {return err}
	case opRecur:
		if pn.rec == nil {pn.rec = in.recurOf(pn.s)}
		rn, ok := pn.rec.(*recurNode)
		if !ok {return fmt.Errorf("снимок: запись %d — recur не по форме", i)}
		k.rn = rn
	case opOrder:
		s := nested(o["Sort"])
		if s == nil {return fmt.Errorf("снимок: запись %d — нет состояния order", i)}
		st := &sortSt{name: ktext(s["Name"]), width: kint(s["Width"]), lo: kint(s["Lo"]), mid: kint(s["Mid"]), hi: kint(s["Hi"]), i: kint(s["I"]), j: kint(s["J"]), o: kint(s["O"]), on: kflag(s["On"]), a: items(s["A"])}
		if st.fb, err = bind(s["Fb"]); err != nil {return err}
		st.b = make([]format.Value, len(st.a))
		copy(st.b, items(s["B"]))
		k.aux = st
	case opVecsl:
		if s := nested(o["Vecsl"]); s != nil {
			st := &vecslSt{str: ktext(s["Str"]), name: ktext(s["Name"]), n: kint(s["N"]), last: kint(s["Last"]), j: kint(s["J"])}
			if st.fb, err = bind(s["Fb"]); err != nil {return err}
			for _, g := range items(s["Ix"]) {var ns []int; for _, x := range g.Items {ns = append(ns, kint([]format.Value{x}))}; st.ix = append(st.ix, ns)}
			st.out.WriteString(ktext(s["Out"]))
			k.aux = st}}}
in.steps, in.allowed, in.caveo = kint(param["Steps"]), kint(param["Allowed"]), kint(param["Caveo"])
in.Used, in.Unknown = nil, nil
for _, u := range param["Used"] {in.Used = append(in.Used, u.Text)}
for _, u := range param["Unknown"] {in.Unknown = append(in.Unknown, u.Text)}
in.pends = in.pends[:0]
for _, pg := range param["Pends"] {
	o := objs[pg.Text]
	if o == nil || kind[pg.Text] != snapPend {return fmt.Errorf("снимок: вопрос %s — нет такого", pg.Text)}
	in.pends = append(in.pends, pend{Q: ktext(o["Q"]), Text: ktext(o["Text"]), Limit: kflag(o["Limit"]), N: kint(o["N"]), lvl: 1})}
var err error
if in.resume, err = one(param["Acc"]); err != nil {return err}
defVer.Add(1); return nil }
// slotAt: узел записи i — слот предикации записи-блока под ней: левый (ph 2) или правый (ph 9)
func (in *Interp) slotAt(i int) (nodus, error) {
if i == 0 || in.ks[i-1].op != opBlock {return nil, fmt.Errorf("снимок: под записью %d нет блока", i)}
p := &in.ks[i-1]
if p.i >= len(p.bn.preds) {return nil, fmt.Errorf("снимок: запись %d — нет предикации %d", i, p.i)}
pn := &p.bn.preds[p.i]
switch {
case p.ph == 2: return pn.left, nil
case p.ph == 9 && pn.right != nil: return pn.right, nil}
return nil, fmt.Errorf("снимок: запись %d — блок под ней не вычисляет слот", i) }
// Contin: продолжить восстановленную машину — сначала вопрос, который задавался, затем записи; ответ — значение строки
func (in *Interp) Contin() (format.Value, error) {
acc := in.resume
in.resume = none
return in.loopAt(0, acc) }
// vterm, vstr, vnum: терм, строка, целое значением
func vterm(s string) format.Value { return format.Value{Kind: format.Term, Text: s} }
func vstr(s string) format.Value { return format.Value{Kind: format.String, Text: s} }
func vnum(n int) format.Value { return format.Value{Kind: format.Integer, Text: strconv.Itoa(n)} }
// varr: значения блоком [ … ] в одну строку (aline)
func varr(vs []format.Value) format.Value { return format.Value{Kind: format.Array, Items: aline(vs, true)} }
// keyed: определение «Ключ : значение» объекта o (ключ — терм или строка, clavis)
func keyed(o *[]format.Value, k string, v ...format.Value) {
*o = append(append(*o, clavis(k), format.Value{Kind: format.Op, Text: ":"}), v...) }
// aline: значения без строк файла — перевод строки между предикациями (seq: на этом уровне и в блоках [ ]) становится « . »
func aline(vs []format.Value, seq bool) []format.Value {
var out []format.Value
dot := func(v format.Value) bool {return v.Kind == format.Op && v.Text == "."}
for i, v := range vs {
	if seq && i > 0 && v.Line > vs[i-1].End && vs[i-1].End > 0 && !dot(v) && !dot(vs[i-1]) {out = append(out, format.Value{Kind: format.Op, Text: "."})}
	v.Line, v.End, v.Items = 0, 0, aline(v.Items, v.Kind == format.Array)
	out = append(out, v)}; return out }
// one: одно значение ключа
func one(vs []format.Value) (format.Value, error) {
if len(vs) != 1 {return none, fmt.Errorf("снимок: не одно значение: %s", format.Canon(vs))}; return vs[0], nil }
// items: значения блока [ … ] ключа
func items(vs []format.Value) []format.Value {
if len(vs) == 1 && vs[0].Kind == format.Array {return vs[0].Items}; return nil }
// kint, kflag, ktext: целое (нет — 0), флаг (нет — @false), текст строки ключа
func kint(vs []format.Value) int {
if len(vs) != 1 {return 0}
n, _ := strconv.Atoi(vs[0].Text); return n }
func kflag(vs []format.Value) bool { return len(vs) == 1 && vs[0].Text == vtrue.Text }
func ktext(vs []format.Value) string {
if len(vs) != 1 {return ""}; return vs[0].Text }
// nested: вложенный объект ключа — его определения
func nested(vs []format.Value) map[string][]format.Value {
if len(vs) != 1 || vs[0].Kind != format.Object {return nil}
o := map[string][]format.Value{}
for _, e := range vs[0].Entries() {o[e.Key.Text] = e.Value}; return o }
