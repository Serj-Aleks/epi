// epi/script/disp/machn.go
// machn: выполнение явным стеком (ks) вместо стека Go — всё, что нужно продолжить, лежит в записях (kont), а не в вызовах Go;
// узел (nodEval, nodus.go) даёт значение сразу или кладёт запись; запись выполняется по частям (ph), значение ребёнка приходит в acc
package disp
import ("errors"; "fmt"; "epi/script/format")
// loop: выполнять записи выше base, пока не кончатся; ошибка или нераспознанное внутри fixer (caught) — до ближайшей записи fixer выше base,
// она даёт пару с текстом; лимит (Stopped) и всё без fixer — записи снимаются (вызовы фреймов возвращают ячейки), ошибка — вверх
func (in *Interp) loop(base int) (format.Value, error) { return in.loopAt(base, none) }
// loopAt: loop, значение последней выполненной записи — acc (продолжение после снимка — Contin)
func (in *Interp) loopAt(base int, acc format.Value) (format.Value, error) {
in.nest++
defer func() {for in.pendAt() {in.pends = in.pends[:len(in.pends)-1]}; in.nest--}()
for {
	err, pan := in.motor(base, &acc)
	if err == nil && pan == nil {return acc, nil}
	f := len(in.ks) - 1
	for f >= base && in.ks[f].op != opFixer {f--}
	var stop Stopped
	msg := ""
	if pan != nil {
		c, ok := pan.(caught)
		if !ok || f < base {in.unwind(base); panic(pan)}
		msg = c.msg} else {
		if f < base || errors.As(err, &stop) {in.unwind(base); return none, err}
		msg = err.Error()}
	in.unwind(f + 1)
	in.caveo--
	in.pop()
	acc = format.Value{Kind: format.Array, Items: []format.Value{none, {Kind: format.String, Text: msg}}}} }
// motor: записи по очереди; после каждой — отложенные вопросы (askAt), в том числе при ошибке; паника — в pan (loop решает, кто её примет)
func (in *Interp) motor(base int, acc *format.Value) (err error, pan any) {
defer func() {if r := recover(); r != nil {pan = r}}()
if in.pendAt() {if err = in.askAt(acc); err != nil {return err, nil}}
for len(in.ks) > base {
	switch in.ks[len(in.ks)-1].op {
	case opBlock: err = in.kBlock(acc)
	case opPrep: err = in.kPrep(acc)
	case opVia: err = in.kViam(acc)
	case opDef: err = in.kDef(acc)
	case opCall: err = in.kCall(acc)
	case opRecur: err = in.kRecur(acc)
	case opReduc: err = in.kReduc(acc)
	case opOrder: err = in.kOrder(acc)
	case opVecsl: err = in.kVecsl(acc)
	case opMistk: err = in.kMistk(acc)
	case opFixer: err = in.kFixer(acc)}
	if in.pendAt() {if e := in.askAt(acc); err == nil {err = e}}
	if err != nil {return err, nil}}
return nil, nil }
// unwind: снять записи выше base; вызов фрейма, вошедший в тело, возвращает ячейки; fixer — глубина caveo
func (in *Interp) unwind(base int) {
for i := len(in.ks) - 1; i >= base; i-- {
	switch k := &in.ks[i]; {
	case k.op == opCall && k.ph > 0: in.exit(k)
	case k.op == opFixer: in.caveo--}}
clear(in.ks[base:]); in.ks = in.ks[:base] }
// push: новая запись — место в ks без копирования записи целиком; op, ph, i, env заданы, остальное пишет сама запись до чтения
func (in *Interp) push(op uint8, env *Env) *kont {
if len(in.ks) == cap(in.ks) {in.ks = append(in.ks, kont{})} else {in.ks = in.ks[:len(in.ks)+1]}
k := &in.ks[len(in.ks)-1]
k.op, k.ph, k.i, k.env = op, 0, 0, env; return k }
// pop: запись выполнена; не обнуляется (поля пишет push и сама запись)
func (in *Interp) pop() { in.ks = in.ks[:len(in.ks)-1] }
// pushBlock: блок узлами — запись
func (in *Interp) pushBlock(bn *blockNode, env *Env) { in.push(opBlock, env).bn = bn }
// evalVals: блок как block — значение-данные сразу (одним шагом), иначе запись; true — запись положена
func (in *Interp) evalVals(vs []format.Value, env *Env, out *format.Value) (bool, error) {
if len(vs) == 1 && datum(vs[0]) {*out = vs[0]; return false, in.step()}
in.pushBlock(in.blockOf(vs), env); return true, nil }
// kBlock: блок — одно значение — сразу операнд; Forma; модель с истинным левым слотом завершает блок, с ложным — дальше; иначе — последняя;
// блок кончился ложной моделью (cnt = 1) — lapse: ни один переход не сработал, «иначе» нет;
// ph: 0 — начало, 1 — очередная предикация (i), 2 — левый слот вычислен, 3 — результат Forma, 9 — значение блока в acc
func (in *Interp) kBlock(acc *format.Value) error {
ki := len(in.ks) - 1
k := &in.ks[ki]
for {
	switch k.ph {
	case 0:
		if bn := k.bn; bn.one != nil {
			if err := in.step(); err != nil {return err}
			k.ph = 9
			if p, err := in.nodEval(bn.one, k.env, acc); err != nil || p {return err}
			k = &in.ks[ki]; continue}
		k.res, k.ph, k.cnt = none, 1, 0
	case 1:
		if in.pendAt() {return nil}
		if k.i >= len(k.bn.preds) {in.lapse = k.cnt == 1; in.pop(); *acc = k.res; return nil}
		pn := &k.bn.preds[k.i]
		if pn.cand != nil {
			cur, ok, err := in.formaNode(pn, k.env)
			if err != nil {return err}
			if k = &in.ks[ki]; ok {
				k.ph = 3
				if p, err := in.evalVals(cur, k.env, acc); err != nil || p {return err}
				k = &in.ks[ki]; continue}}
		if err := in.step(); err != nil {return err}
		if !pn.ok {in.unknown(pn.toks, "не распознана"+caseHint(pn.toks, k.env)); k = &in.ks[ki]; k.res, k.cnt = none, 0; k.i++; continue}
		k.ph = 2
		if p, err := in.nodEval(pn.left, k.env, acc); err != nil || p {return err}
		k = &in.ks[ki]
	case 2:
		pn := &k.bn.preds[k.i]
		if pn.right == nil {k.res, k.ph, k.cnt = *acc, 1, 0; k.i++; continue}
		switch acc.Text {
		case "@true":
			k.ph = 9
			if p, err := in.nodEval(pn.right, k.env, acc); err != nil || p {return err}
			k = &in.ks[ki]
		case "@false": k.res, k.ph, k.cnt = none, 1, 1; k.i++
		default: return fmt.Errorf("строка %d: левый слот модели дал не флаг: %s", pn.toks[0].Line, *acc)}
	case 3: k.res, k.ph, k.cnt = *acc, 1, 0; k.i++
	case 9: in.lapse = false; in.pop(); return nil}} }
// kPrep: препозиция символа — операнды по очереди, затем интерпретатор (kern); ph: 0 — начало, 1 — a вычислен, 2 — b вычислен
func (in *Interp) kPrep(acc *format.Value) error {
ki := len(in.ks) - 1
k := &in.ks[ki]
n := k.pn
switch k.ph {
case 0:
	k.ph = 1
	if p, err := in.nodEval(n.a, k.env, acc); err != nil || p {return err}
	k = &in.ks[ki]
	fallthrough
case 1:
	if n.s.prefix != nil {in.pop(); return in.kernAt(n, nil, acc)}
	k.va, k.ph = *acc, 2
	if p, err := in.nodEval(n.b, k.env, acc); err != nil || p {return err}
	k = &in.ks[ki]}
in.pop(); return in.kernAt(n, &k.va, acc) }
// kernAt: kern, значение — в out
func (in *Interp) kernAt(n *prepNode, a *format.Value, out *format.Value) error {
v, err := in.kern(n, a, *out); *out = v; return err }
// kViam: препозиция-алиас на фрейм с ролями In — операнды по порядку ролей (res), затем вызов фрейма; ph: 0 — очередной операнд (i), 1 — он вычислен;
// цепочка — 2, 3 (catena)
func (in *Interp) kViam(acc *format.Value) error {
ki := len(in.ks) - 1
k := &in.ks[ki]
n := k.pn
if k.ph >= 2 {return in.catena(acc)}
for {
	if k.ph == 1 {k.res.Items = append(k.res.Items, *acc); k.ph = 0}
	if k.i >= 2 {break}
	side := n.a
	if k.i == 1 {side = n.b}
	k.i++
	if side == nil {continue}
	k.ph = 1
	if p, err := in.nodEval(side, k.env, acc); err != nil || p {return err}
	k = &in.ks[ki]}
if n.cat {k.ph = 2; return in.catena(acc)}
t := *n.ptok()
for depth := 0; depth < 16; depth++ {b, _ := k.env.find(t.Text); if b == nil || len(b.pred) != 1 || b.pred[0].Kind != format.Term {break}; t = b.pred[0]}
if !format.IsPrepTerm(t.Text) {in.useName(t.Text)}
name, frame, args, env := n.ptok().Text, k.fr, k.res, k.env
in.pop(); in.pushCall(name, frame, args, env); return nil }
// catena: цепочка «п : [ Фрейм п … ]» — цели по порядку (cnt) на операндах res: фрейм с ролями In — вызов (ph 3), отказ — его тело исчерпано без перехода (refuse);
// препозиция — её интерпретаторы ядра, первый принявший; никто не принял — не распознано; ph 2 — очередная цель
func (in *Interp) catena(acc *format.Value) error {
ki := len(in.ks) - 1
k := &in.ks[ki]
n := k.pn
if k.ph == 3 {if !in.refuse {in.pop(); return nil}; k.cnt, k.ph = k.cnt+1, 2}
ts := k.fr.pred[0].Items
for ; k.cnt < len(ts); k.cnt++ {
	t := ts[k.cnt]
	sym, fb, cat := "", (*binding)(nil), false
	if t.Kind == format.Term && !format.IsPrepTerm(t.Text) {fb, _ = k.env.findFrame(t.Text)} else {sym, fb, cat = resolve(t, k.env)}
	if cat || fb == nil && sym == "" || fb != nil && (len(fb.pred) != 1 || fb.pred[0].Kind != format.Array || roleNames(fb, "In") == nil) {
		in.pop(); in.unknown(n.s.toks(), fmt.Sprintf("— в цепочке «%s» цель «%s» — не фрейм с ролями In и не препозиция", n.ptok().Text, t.Text)); *acc = none; return nil}
	if fb != nil {
		in.useName(t.Text)
		k.ph = 3
		in.pushCall(t.Text, fb, k.res, k.env); return nil}
	v, ok, err := in.kernTry(in.prepAll(sym), k.res.Items)
	if err != nil {in.pop(); return err}
	if ok {in.pop(); *acc = v; return nil}}
in.pop(); in.unknown(n.s.toks(), fmt.Sprintf("— «%s» (%s) не интерпретирует такие аргументы", n.ptok().Text, format.Canon(ts))); *acc = none; return nil }
// kDef: «Фрейм.Параметр : ( … )» — блок вычислен, значение в параметр
func (in *Interp) kDef(acc *format.Value) error {
k := &in.ks[len(in.ks)-1]
if k.ph == 0 {k.ph = 1; in.pushBlock(k.dn.now, k.env); return nil}
v := *acc
*acc = none
in.pop(); return in.store(k.dn, v, nil, k.env) }
