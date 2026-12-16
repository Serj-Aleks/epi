```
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
```
[[Binding]] [[BlockOf]] [[Canon]] [[DefNode]] [[DefVer]] [[Entries]] [[Env]] [[Interp]] [[Items]] [[Kflag]] [[Kind]] [[Kint]] [[Ktext]] [[Model]] [[Nested]] [[None]] [[One]] [[OpBlock]] [[OpNames]] [[Own]] [[Pend]] [[Place]] [[PrepNode]] [[Pset]] [[Push]] [[RecurNode]] [[RecurOf]] [[SlotAt]] [[Slots]] [[SnapPend]] [[SortSt]] [[Symb]] [[Value]] [[VecslSt]]
