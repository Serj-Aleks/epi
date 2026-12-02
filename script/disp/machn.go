// epi/script/disp/machn.go
// machn: проба — выполнение узлов явным стеком (ks) вместо стека Go: всё, что нужно продолжить, лежит в ks, а не в вызовах Go;
// узлы без своей записи в ks (spec, raw, viaFrame, Forma, Ex-блок) выполняются, как прежде, вложенной машиной
package disp
import ("fmt"; "slices"; "strconv"; "strings"; "epi/script/format")
const (opBlock = iota; opPrep; opDef; opCall; opRecur)
// kont: запись стека — узел, его контекст и место (ph), где продолжить; значение ребёнка — в in.acc
type kont struct {
	op, ph uint8
	local  bool
	i, cnt int
	mark   int
	env    *Env
	bn     *blockNode
	pn     *prepNode
	dn     *defNode
	rn     *recurNode
	fr     *binding
	name   string
	keep   []string
	olds   []*binding
	res    format.Value
	va     format.Value}
// loop: выполнять записи выше base, пока не кончатся; ошибка и паника (caught) — записи снимаются, вызовы фреймов возвращают ячейки
func (in *Interp) loop(base int) (v format.Value, err error) {
defer func() {if r := recover(); r != nil {in.unwind(base); panic(r)}}()
acc := none
for len(in.ks) > base {
	switch in.ks[len(in.ks)-1].op {
	case opBlock: err = in.kBlock(&acc)
	case opPrep: err = in.kPrep(&acc)
	case opDef: err = in.kDef(&acc)
	case opCall: err = in.kCall(&acc)
	case opRecur: err = in.kRecur(&acc)}
	if err != nil {in.unwind(base); return none, err}}
return acc, nil }
// unwind: снять записи выше base; вызов фрейма, вошедший в тело, возвращает ячейки
func (in *Interp) unwind(base int) {
for i := len(in.ks) - 1; i >= base; i-- {if k := &in.ks[i]; k.op == opCall && k.ph > 0 {in.leave(k)}}
clear(in.ks[base:]); in.ks = in.ks[:base] }
// pop: запись выполнена; запись не обнуляется (поля пишет push и сама запись)
func (in *Interp) pop() { in.ks = in.ks[:len(in.ks)-1] }
// push: новая запись — место в ks без копирования записи целиком; op, ph, i, env заданы, остальное пишет сама запись до чтения
func (in *Interp) push(op uint8, env *Env) *kont {
if len(in.ks) == cap(in.ks) {in.ks = append(in.ks, kont{})} else {in.ks = in.ks[:len(in.ks)+1]}
k := &in.ks[len(in.ks)-1]
k.op, k.ph, k.i, k.env = op, 0, 0, env; return k }
// pushBlock: блок узлами — запись
func (in *Interp) pushBlock(bn *blockNode, env *Env) { in.push(opBlock, env).bn = bn }
// evalVals: блок как block — значение-данные сразу (одним шагом), иначе запись; true — запись положена
func (in *Interp) evalVals(vs []format.Value, env *Env, out *format.Value) (bool, error) {
if len(vs) == 1 && datum(vs[0]) {*out = vs[0]; return false, in.step()}
in.pushBlock(in.blockOf(vs), env); return true, nil }
// eval: узел — значение сразу (false) или запись в ks (true; значение придёт следующей записи)
func (in *Interp) eval(n nodus, env *Env, out *format.Value) (bool, error) {
switch n := n.(type) {
case litNode: *out = n.v; return false, nil
case *exprNode:
	if n.arr {env = NewEnv(env)}
	in.pushBlock(n.b, env); return true, nil
case *paramNode:
	fb := lookup(&n.l, n.fk, env)
	if fb == nil {fb, _ = env.findFrame(n.frame)}
	if fb == nil {in.unknown(n.a, fmt.Sprintf("— фрейм «%s» не определён", n.frame)); *out = none; return false, nil}
	ps := fb.params
	if ps != n.ps && ps != nil {if i, ok := ps.idx[n.pk]; ok {n.ps, n.i = ps, i}}
	if ps == nil || ps != n.ps || n.i >= len(ps.cells) || ps.cells[n.i] == nil {in.unknown(n.a, fmt.Sprintf("— у фрейма «%s» нет параметра «%s»", n.frame, n.param)); *out = none; return false, nil}
	pb := ps.cells[n.i]
	if len(pb.pred) == 1 && datum(pb.pred[0]) {*out = pb.pred[0]; return false, in.step()}
	if &pb.pred[0] != n.lp || len(pb.pred) != n.ln {n.lp, n.ln, n.lb = &pb.pred[0], len(pb.pred), in.blockOf(pb.pred)}
	in.pushBlock(n.lb, pb.env); return true, nil
case *prepNode:
	sym, frame := n.prep(in, env)
	var v format.Value
	var err error
	switch {
	case frame != nil: v, err = in.viaFrame(n, frame, env); *out = v; return false, err
	case sym == "recur":
		if n.rec == nil {n.rec = in.recurOf(n.s)}
		if rn, ok := n.rec.(*recurNode); ok {in.push(opRecur, env).rn = rn; return true, nil}
		v, err = n.rec.run(in, env); *out = v; return false, err
	case n.spec != nil: v, err = n.spec(in, n.s, env); *out = v; return false, err
	case n.raw: v, err = in.rawPrep(n, sym); *out = v; return false, err}
	in.push(opPrep, env).pn = n; return true, nil
case *defNode:
	if !n.field {v, err := in.defName(n.s, env); *out = v; return false, err}
	if n.now == nil {*out = none; return false, in.store(n, none, n.s.val, env)}
	in.push(opDef, env).dn = n; return true, nil
case *applyNode:
	name := n.a[0].Text
	b := lookup(&n.l, n.key, env)
	if b == nil {b, _ = env.findFrame(name)}
	if b == nil {in.unknown(n.a, "— имя не определено"); *out = none; return false, nil}
	if len(b.pred) == 1 && b.pred[0].Kind == format.Array {
		in.useName(name)
		args := format.Value{Kind: format.Object}
		if len(n.a) == 2 {args = n.a[1]}
		in.pushCall(name, b, args, env); return true, nil}
	if len(b.pred) == 0 {*out = frameValue(b); return false, nil}
	if len(n.a) == 2 {in.unknown(n.a, "— «"+name+"» не фрейм"); *out = none; return false, nil}
	return in.evalVals(b.pred, b.env, out)}
v, err := n.run(in, env); *out = v; return false, err }
// kBlock: блок — как runBlock; ph: 0 — начало, 1 — очередная предикация (i), 2 — левый слот вычислен (acc), 9 — значение блока в acc
func (in *Interp) kBlock(acc *format.Value) error {
ki := len(in.ks) - 1
k := &in.ks[ki]
var p bool
var err error
for {
	switch k.ph {
	case 0:
		if bn := k.bn; bn.one != nil {
			if err := in.step(); err != nil {return err}
			k.ph = 9
			if p, err = in.eval(bn.one, k.env, acc); err != nil || p {return err}
			k = &in.ks[ki]; continue}
		k.res, k.ph = none, 1
	case 1:
		if k.i >= len(k.bn.preds) {in.pop(); *acc = k.res; return nil}
		pn := &k.bn.preds[k.i]
		if pn.cand != nil {
			v, ok, err := in.formaNode(pn, k.env)
			if err != nil {return err}
			if k = &in.ks[ki]; ok {k.res = v; k.i++; continue}}
		if err := in.step(); err != nil {return err}
		if !pn.ok {in.unknown(pn.toks, "не распознана"+caseHint(pn.toks, k.env)); k = &in.ks[ki]; k.res = none; k.i++; continue}
		k.ph = 2
		if p, err = in.eval(pn.left, k.env, acc); err != nil || p {return err}
		k = &in.ks[ki]
	case 2:
		pn := &k.bn.preds[k.i]
		if pn.right == nil {k.res, k.ph = *acc, 1; k.i++; continue}
		switch acc.Text {
		case "@true":
			k.ph = 9
			if p, err = in.eval(pn.right, k.env, acc); err != nil || p {return err}
			k = &in.ks[ki]
		case "@false": k.res, k.ph = none, 1; k.i++
		default: return fmt.Errorf("строка %d: левый слот модели дал не флаг: %s", pn.toks[0].Line, *acc)}
	case 9: in.pop(); return nil}} }
// kPrep: препозиция символа — операнды по очереди, затем интерпретатор (kern); ph: 0 — начало, 1 — a вычислен, 2 — b вычислен
func (in *Interp) kPrep(acc *format.Value) error {
ki := len(in.ks) - 1
k := &in.ks[ki]
n := k.pn
var p bool
var err error
switch k.ph {
case 0:
	k.ph = 1
	if p, err = in.eval(n.a, k.env, acc); err != nil || p {return err}
	k = &in.ks[ki]
	fallthrough
case 1:
	if n.s.prefix != nil {in.pop(); return in.kernTo(n, nil, acc)}
	k.va, k.ph = *acc, 2
	if p, err = in.eval(n.b, k.env, acc); err != nil || p {return err}
	k = &in.ks[ki]}
in.pop(); return in.kernTo(n, &k.va, acc) }
// kDef: «Фрейм.Параметр : ( … )» — блок вычислен, значение в параметр
func (in *Interp) kDef(acc *format.Value) error {
k := &in.ks[len(in.ks)-1]
if k.ph == 0 {k.ph = 1; in.pushBlock(k.dn.now, k.env); return nil}
v := *acc
*acc = none
in.pop(); return in.store(k.dn, v, nil, k.env) }
// pushCall: вызов фрейма — запись
func (in *Interp) pushCall(name string, frame *binding, args format.Value, env *Env) {
k := in.push(opCall, env)
k.name, k.fr, k.va, k.local, k.keep, k.olds = name, frame, args, false, nil, nil }
// kCall: вызов фрейма — как call; ph: 0 — вход (роли, аргументы), 1 — аргументы, 2 — тело выполнено (Ex), 3 — Ex вычислен; выход — leave
func (in *Interp) kCall(acc *format.Value) error {
ki := len(in.ks) - 1
k := &in.ks[ki]
frame := k.fr
ps := frame.ps()
var p bool
var err error
switch k.ph {
case 0:
	name, args, env := k.name, k.va, k.env
	inb := ps.held("In")
	roles, rkeys := ps.rolesOf(inb)
	es, pos := args.Entries(), 0
	if args.Kind == format.Array {pos = min(len(args.Items), len(roles))}
	if err := in.callCheck(name, ps, inb, roles, rkeys, args, es, pos); err != nil {return err}
	inst := NewEnv(frame.env)
	for j := range roles {if pb := ps.held(rkeys[j]); pb != nil {pb.kept = true; inst.place(rkeys[j], pb)}}
	if inb != nil || ps.held("Ex") != nil {
		k.local, k.mark, k.cnt = true, len(in.stack), len(ps.cells)
		in.stack = append(in.stack, ps.cells...)
		for _, c := range ps.cells {if c != nil {c.kept = true}}
		frame.depth++}
	k.ph = 1
	bs := make([]binding, len(es)+pos)
	bind := func(key string, val []format.Value) error {
		b := &bs[0]
		bs = bs[1:]
		b.pred, b.env, b.kept = val, env, true
		if len(val) == 1 && val[0].Kind == format.Expr {v, err := in.evalOperand(val, env, false); if err != nil {return err}; b.one[0] = v; b.pred = b.one[:]}
		if k := &in.ks[ki]; !k.local && !slices.Contains(k.keep, key) {o := ps.held(key); if o != nil {o.kept = true}; k.keep, k.olds = append(k.keep, key), append(k.olds, o)}
		inst.place(key, b); ps.fill(key, b); return nil}
	for _, e := range es {if err := bind(format.Key(e.Key.Text), e.Value); err != nil {return err}}
	for i := 0; i < pos; i++ {if err := bind(rkeys[i], args.Items[i:i+1]); err != nil {return err}}
	if err := in.step(); err != nil {return err}
	in.ks[ki].ph = 2
	if p, err = in.evalVals(frame.pred[0].Items, inst, acc); err != nil || p {return err}
	k = &in.ks[ki]
	fallthrough
case 2:
	if pb := ps.held("Ex"); pb != nil && len(pb.pred) == 1 && pb.pred[0].Kind == format.Term {
		xb := ps.held(format.Key(pb.pred[0].Text))
		if xb == nil {in.leave(k); in.pop(); *acc = none; return nil}
		k.ph = 3
		if p, err = in.evalVals(xb.pred, xb.env, acc); err != nil || p {return err}
		k = &in.ks[ki]
	} else if ex := roleNames(frame, "Ex"); len(ex) > 0 {
		v := format.Value{Kind: format.Object, Items: []format.Value{}}
		for _, n := range ex {
			x := none
			if pb := ps.held(format.Key(n)); pb != nil {if x, _, err = in.block(pb.pred, pb.env); err != nil {return err}}
			v.Items = append(v.Items, format.Value{Kind: format.Term, Text: n}, format.Value{Kind: format.Op, Text: ":"}, x)}
		k = &in.ks[ki]; *acc = v}}
in.leave(k); in.pop(); return nil }
// kernTo: kern, значение — в out
func (in *Interp) kernTo(n *prepNode, a *format.Value, b *format.Value, ) error {
v, err := in.kern(n, a, *b); *b = v; return err }
// callCheck: ошибки вызова — в In не роли, значений больше ролей, у роли нет значения
func (in *Interp) callCheck(name string, ps *pset, inb *binding, roles, rkeys []string, args format.Value, es []format.Entry, pos int) error {
if ps.bad {return fmt.Errorf("%s.In : %s — в In имена ролей с прописной, а не значения; значение подаётся при вызове: %s [ … ]", name, format.Canon(inb.pred), name)}
if args.Kind == format.Array && len(args.Items) > len(roles) {return fmt.Errorf("%s: подано значений %d, ролей %d (%s.In : [ %s ])", name, len(args.Items), len(roles), name, strings.Join(roles, " "))}
for j, r := range roles {
	given := ps.held(rkeys[j]) != nil
	for _, e := range es {given = given || format.SameTerm(e.Key.Text, r)}
	for i := 0; i < pos && !given; i++ {given = rkeys[i] == rkeys[j]}
	if !given {return fmt.Errorf("%s: нет значения роли %s — подайте при вызове: %s [ %s ], или задайте по умолчанию: %s.%s : …", name, r, name, strings.Join(roles, " "), name, r)}}; return nil }
// leave: выход из вызова — ячейки фрейма как до вызова
func (in *Interp) leave(k *kont) {
ps := k.fr.ps()
if k.local {ps.cells = append(ps.cells[:0], in.stack[k.mark:k.mark+k.cnt]...); in.stack = in.stack[:k.mark]; k.fr.depth--; return}
for i, key := range k.keep {ps.cells[ps.idx[key]] = k.olds[i]} }
// kRecur: цикл — как recurNode.run; ph: 0 — начало, 1 — In вычислен (acc), 2 — очередной шаг (i), 3 — Corpus шага выполнен (acc)
func (in *Interp) kRecur(acc *format.Value) error {
ki := len(in.ks) - 1
k := &in.ks[ki]
n := k.rn
var p bool
var err error
for {
	switch k.ph {
	case 0:
		k.ph = 1
		if p, err = in.eval(n.src, k.env, acc); err != nil || p {return err}
		k = &in.ks[ki]
	case 1:
		count := -1
		if f, integer, isNum := num(acc); isNum {
			if !integer || f < 0 || f > float64(in.Limit) {in.unknown(n.s.toks(), "— recur — In-число: целое от 0 до лимита шагов"); in.pop(); *acc = none; return nil}
			count = int(f)} else if acc.Kind != format.Array {in.unknown(n.s.toks(), "— recur — In должен быть блоком [ … ], числом или их именем"); in.pop(); *acc = none; return nil}
		k = &in.ks[ki]
		k.va, k.cnt, k.res, k.ph = *acc, count, none, 2
	case 2:
		var it format.Value
		if k.cnt >= 0 && k.i < k.cnt {it = format.Value{Kind: format.Integer, Text: strconv.Itoa(k.i + 1)}} else if k.cnt < 0 && k.i < len(k.va.Items) {it = k.va.Items[k.i]} else {
			if n.zn != len(in.Frames) {n.zf, n.zn = in.FrameOf("zycle"), len(in.Frames)}
			in.use(n.zf); in.pop(); *acc = k.res; return nil}
		env := k.env
		if it.Kind == format.Expr {if it, _, err = in.block(it.Items, env); err != nil {return err}}
		if err := in.store(&n.as, it, nil, env); err != nil {return err}
		if err := in.step(); err != nil {return err}
		in.ks[ki].ph = 3
		in.pushBlock(n.body, env); return nil
	case 3: k.res, k.ph = *acc, 2; k.i++}} }
