// epi/script/disp/nodus.go
// nodus: ядро выполнения — блок разбирается в узлы один раз; узел помнит найденное (связь имени, препозицию, ячейку параметра), пока версия определений та же
package disp
import ("fmt"; "epi/script/format")
// lookup: связь имени, как env.find; ближайший контекст смотрится всегда, дальше — запомненное, пока версия и контекст-родитель те же
func lookup(l *look, key string, env *Env) *binding {
if b, ok := env.own(key); ok {return b}
p, v := env.parent, defVer.Load()
if l.ver == v && l.from == p {return l.b}
var b *binding
for c := p; c != nil; c = c.parent {if x, ok := c.own(key); ok {b = x; break}}
l.ver, l.from, l.b = v, p, b; return b }
// blockOf: блок, разобранный в узлы, — один раз на блок (ключ — начало и длина); больше 10000 блоков — память сбрасывается
func (in *Interp) blockOf(vs []format.Value) *blockNode {
if len(vs) == 0 {return &blockNode{}}
k := blockKey{&vs[0], len(vs)}
if bn, ok := in.nodi[k]; ok {return bn}
bn := &blockNode{}
if len(vs) == 1 && vs[0].Kind != format.Op && !isPrepTok(vs[0]) {bn.one = in.operandOf(vs, false)} else {
	for _, seg := range segments(vs) {
		p := readPred(seg, in.Raw)
		pn := predNode{seg: seg, toks: p.toks, ok: p.ok}
		for _, t := range seg {if t.Kind == format.Term && format.IsPrepTerm(t.Text) && in.Raw[t.Text] == nil {pn.cand = append(pn.cand, t.Text)}}
		if p.ok {
			pn.left = in.slotOf(p.left, false)
			if p.right != nil {pn.right = in.slotOf(p.right, true)}}
		bn.preds = append(bn.preds, pn)}}
if in.nodi == nil || len(in.nodi) > 10000 {in.nodi = map[blockKey]*blockNode{}}
in.nodi[k] = bn; return bn }
// runBlock: блок узлами — как block: одно значение — сразу операнд; Forma; модель с истинным левым слотом завершает блок, с ложным — дальше; иначе — последняя
func (in *Interp) runBlock(bn *blockNode, env *Env) (format.Value, bool, error) {
if bn.one != nil {if err := in.step(); err != nil {return none, false, err}; v, err := bn.one.run(in, env); return v, false, err}
res := none
for i := range bn.preds {
	pn := &bn.preds[i]
	if pn.cand != nil {if v, ok, err := in.formaNode(pn, env); err != nil {return none, false, err} else if ok {res = v; continue}}
	if err := in.step(); err != nil {return none, false, err}
	if !pn.ok {in.unknown(pn.toks, "не распознана"+caseHint(pn.toks, env)); res = none; continue}
	if pn.right == nil {
		v, err := pn.left.run(in, env)
		if err != nil {return none, false, err}
		res = v; continue}
	if f, err := pn.left.run(in, env); err != nil {return none, false, err} else {
		switch f.Text {
		case "@true":
			v, err := pn.right.run(in, env); return v, true, err
		case "@false":
			res = none
		default: return none, false, fmt.Errorf("строка %d: левый слот модели дал не флаг: %s", pn.toks[0].Line, f)}}}; return res, false, nil }
// formaNode: препозиция-терм без интерпретатора — правила Forma фреймов (forma); у всех есть интерпретатор — нет, и это запомнено до смены числа фреймов (kn)
func (in *Interp) formaNode(pn *predNode, env *Env) (format.Value, bool, error) {
if pn.kn == len(in.Frames) {return none, false, nil}
for _, c := range pn.cand {if p, _ := in.prepOf(c); p == nil {return in.forma(pn.seg, env)}}
pn.kn = len(in.Frames); return none, false, nil }
// slotOf: слот — определение, операнд или препозиция
func (in *Interp) slotOf(s *slot, right bool) nodus {
if s.def != nil {return in.defOf(s)}
if s.op == nil && s.prefix == nil {return in.operandOf(s.a, right)}
ptok := s.op
if s.prefix != nil {ptok = s.prefix}
n := &prepNode{s: s, key: format.Key(ptok.Text), fixed: ptok.Kind == format.Op, sym: ptok.Text}
if len(s.a) > 0 {n.a = in.operandOf(s.a, false)}
if s.op != nil && len(s.b) > 0 {n.b = in.operandOf(s.b, false)}; return n }
// operandOf: операнд — ( ) вычисляется, [ ] правым слотом — блок в своём контексте, иначе данные; терм — аппликация, :терм — значение имени, поле — параметр; 'терм — не распознано (терм как значение — строкой)
func (in *Interp) operandOf(a []format.Value, right bool) nodus {
switch v := a[0]; v.Kind {
case format.Expr: return &exprNode{b: in.blockOf(v.Items)}
case format.Array:
	if right {return &exprNode{b: in.blockOf(v.Items), arr: true}}; return litNode{v}
case format.LitTerm: return &failNode{a: a, why: fmt.Sprintf("— терм как значение пишется строкой: \"%s\"", v.Text[1:])}
case format.GetTerm: return &getNode{a: a}
case format.Term: return &applyNode{a: a, key: format.Key(v.Text)}
case format.Field:
	f, p, ok := splitField(v.Text)
	if !ok {return &failNode{a: a, why: "— параметр пишется «Фрейм.Параметр», оба с прописной буквы"}}
	return &paramNode{a: a, frame: f, param: p, fk: format.Key(f), pk: format.Key(p)}
default: return litNode{v}} }
// defOf: узел определения; «Фрейм.Параметр : …» — field, now: ( … ) вычисляется сейчас, иначе связывается без вычисления; другое определение — defName
func (in *Interp) defOf(s *slot) *defNode {
if s.val == nil {d := *s; d.def = nil; s.val = d.toks()}
d := &defNode{s: s}
if s.alias || s.def.Kind != format.Field {return d}
f, p, ok := splitField(s.def.Text)
if !ok {return d}
d.field, d.frame, d.param, d.fk, d.pk = true, f, p, format.Key(f), format.Key(p)
if len(s.val) == 1 && s.val[0].Kind == format.Expr {d.now = in.blockOf(s.val[0].Items)}; return d }
// evalOperand: значение операнда узлом — для препозиций, которые разбирают слот сами (mistk, vecsl, reduc, order); узел не запоминается
func (in *Interp) evalOperand(a []format.Value, env *Env, right bool) (format.Value, error) { return in.operandOf(a, right).run(in, env) }
func (n litNode) run(in *Interp, env *Env) (format.Value, error) { return n.v, nil }
func (n *exprNode) run(in *Interp, env *Env) (format.Value, error) {
if n.arr {env = NewEnv(env)}
r, _, err := in.runBlock(n.b, env); return r, err }
func (n *failNode) run(in *Interp, env *Env) (format.Value, error) {
in.unknown(n.a, n.why); return none, nil }
func (n *getNode) run(in *Interp, env *Env) (format.Value, error) {
b, _ := env.find(n.a[0].Text[1:])
if b == nil || len(b.pred) != 1 {in.unknown(n.a, "— имя не определено"); return none, nil}; return b.pred[0], nil }
// run: аппликация по имени (или синониму): фрейм с телом — вызов, в Used — его имя; фрейм без тела — блок параметров; иначе модель «имя -> предикация» интерпретируется
func (n *applyNode) run(in *Interp, env *Env) (format.Value, error) {
name := n.a[0].Text
b := lookup(&n.l, n.key, env)
if b == nil {b, _ = env.findFrame(name)}
if b == nil {in.unknown(n.a, "— имя не определено"); return none, nil}
if len(b.pred) == 1 && b.pred[0].Kind == format.Array {
	in.useName(name)
	if len(n.a) == 2 {return in.call(name, b, n.a[1], env)}; return in.call(name, b, format.Value{Kind: format.Object}, env)}
if len(b.pred) == 0 {return frameValue(b), nil}
if len(n.a) == 2 {in.unknown(n.a, "— «"+name+"» не фрейм"); return none, nil}
r, _, err := in.block(b.pred, b.env); return r, err }
// run: параметр из ячейки (фрейм — по имени или синониму); готовое значение — сразу, тем же шагом; живая формула — её узлами
func (n *paramNode) run(in *Interp, env *Env) (format.Value, error) {
fb := lookup(&n.l, n.fk, env)
if fb == nil {fb, _ = env.findFrame(n.frame)}
if fb == nil {in.unknown(n.a, fmt.Sprintf("— фрейм «%s» не определён", n.frame)); return none, nil}
ps := fb.params
if ps != n.ps && ps != nil {if i, ok := ps.idx[n.pk]; ok {n.ps, n.i = ps, i}}
if ps == nil || ps != n.ps || n.i >= len(ps.cells) || ps.cells[n.i] == nil {in.unknown(n.a, fmt.Sprintf("— у фрейма «%s» нет параметра «%s»", n.frame, n.param)); return none, nil}
pb := ps.cells[n.i]
if len(pb.pred) == 1 && datum(pb.pred[0]) {return pb.pred[0], in.step()}
if &pb.pred[0] != n.lp || len(pb.pred) != n.ln {n.lp, n.ln, n.lb = &pb.pred[0], len(pb.pred), in.blockOf(pb.pred)}
r, _, err := in.runBlock(n.lb, pb.env); return r, err }
// run: определение — параметра (store) или другое (defName)
func (n *defNode) run(in *Interp, env *Env) (format.Value, error) {
if !n.field {return in.defName(n.s, env)}
if n.now == nil {return none, in.store(n, none, n.s.val, env)}
v, _, err := in.runBlock(n.now, env)
if err != nil {return none, err}
return none, in.store(n, v, nil, env) }
// store: в параметр узла n — готовое значение v (pred — nil) или живая формула pred; фрейма нет — появляется; пишется в свой фрейм, не в синоним; номер ячейки запомнен;
// связь в ячейке переписывается на месте, если она не сохранена (kept), в ней не было значения, разбираемого в узлы (solid), и запись не идёт в файл (OnParam)
func (in *Interp) store(n *defNode, v format.Value, pred []format.Value, env *Env) error {
if !n.field {in.unknown(n.s.toks(), "— параметр пишется «Фрейм.Параметр», оба с прописной буквы"); return nil}
fb := lookup(&n.l, n.fk, env)
if fb == nil {
	fb = &binding{env: env}
	env.set(n.frame, fb)}
ps := fb.ps()
if ps != n.ps {n.ps, n.i = ps, ps.cellNo(n.pk)}
for len(ps.cells) <= n.i {ps.cells = append(ps.cells, nil)}
c, file := ps.cells[n.i], in.OnParam != nil && fb.depth == 0
if c == nil || c.kept || c.solid || file || (pred == nil && !datum(v)) {c = &binding{}; ps.cells[n.i] = c}
c.env = env
if pred == nil {c.one[0], c.pred, c.solid = v, c.one[:], !datum(v)} else {c.pred = pred}
if file {return in.OnParam(n.frame, n.param, c.pred)}; return nil }
// datum: значение — данные, в узлы не разбирается (block отдаёт его сразу)
func datum(v format.Value) bool {
switch v.Kind {case format.Expr, format.LitTerm, format.GetTerm, format.Term, format.Field, format.Op: return false}; return true }
// run: препозиция — символ (алиасы раскрыты) и его интерпретатор запомнены; алиас на объект-фрейм — вызов фрейма (viaFrame);
// recur — цикл, rescr — переписывание, reduc — список вычисленных значений, order — сортировка, vecsl — замена по шаблону, mistk и fixer — ошибки: разбирают слот сами; Raw — операнд без вычисления
func (n *prepNode) run(in *Interp, env *Env) (format.Value, error) {
sym, frame := n.sym, (*binding)(nil)
if !n.fixed {if b := lookup(&n.l, n.key, env); b != nil {sym, frame = resolve(*n.ptok(), env)}}
if frame != nil {return in.viaFrame(n, frame, env)}
if n.kn != len(in.Frames) || n.ksym != sym {
	n.kf, n.kfr = in.prepOf(sym)
	n.kn, n.ksym, n.raw = len(in.Frames), sym, in.Raw[sym] != nil
	switch sym {
	case "rescr": n.spec = (*Interp).rescr
	case "reduc": n.spec = (*Interp).reduc
	case "order": n.spec = (*Interp).order
	case "vecsl": n.spec = (*Interp).vecsl
	case "mistk": n.spec = (*Interp).raise
	case "fixer": n.spec = (*Interp).fixer
	default: n.spec = nil}}
if sym == "recur" {
	if n.rec == nil {n.rec = in.recurOf(n.s)}; return n.rec.run(in, env)}
if n.spec != nil {return n.spec(in, n.s, env)}
if n.raw {return in.rawPrep(n, sym)}
a, err := n.a.run(in, env)
if err != nil {return none, err}
k := len(in.vals)
if n.s.prefix != nil {in.vals = append(in.vals, a)} else {
	b, err := n.b.run(in, env)
	if err != nil {return none, err}
	in.vals = append(in.vals, a, b)}
if n.kf == nil {in.vals = in.vals[:k]; in.unknown(n.s.toks(), fmt.Sprintf("— нет интерпретатора препозиции «%s»", n.ptok().Text)); return none, nil}
var v format.Value
var ok bool
if n.s.prefix != nil {v, ok = n.kf(nil, &in.vals[k])} else {v, ok = n.kf(&in.vals[k], &in.vals[k+1])}
in.vals = in.vals[:k]
if err := in.RawErr; !ok && err != nil {in.RawErr = nil; return none, err}
if !ok {in.unknown(n.s.toks(), fmt.Sprintf("— «%s» (%s) не интерпретирует такие аргументы", n.ptok().Text, n.kfr.Name)); return none, nil}
in.use(n.kfr); return v, nil }
// ptok: токен препозиции слота
func (n *prepNode) ptok() *format.Value {
if n.s.prefix != nil {return n.s.prefix}; return n.s.op }
// rawPrep: препозиция с операндом без вычисления (Raw: nexus, qwest …) — в начале, с одним операндом
func (in *Interp) rawPrep(n *prepNode, sym string) (format.Value, error) {
s := n.s
if s.prefix == nil || s.op != nil || len(s.a) != 1 {in.unknown(s.toks(), "— «"+sym+"» пишется в начале с одним операндом"); return none, nil}
v, ok := in.Raw[sym](s.a[0])
if err := in.RawErr; !ok && err != nil {in.RawErr = nil; return none, err}
if !ok {in.unknown(s.toks(), "— «"+sym+"» не интерпретирует такой операнд"); return none, nil}
if n.kfr != nil {in.use(n.kfr)}; return v, nil }
// viaFrame: препозиция — алиас на объект-фрейм: «п { … }» — вызов с аргументами; у фрейма с ролями In — и «A п B», «п A»: значения по порядку ролей; в Used — имя объект-фрейма
func (in *Interp) viaFrame(n *prepNode, frame *binding, env *Env) (format.Value, error) {
s, ptok := n.s, n.ptok()
if s.prefix != nil && s.op == nil && len(s.a) == 1 && s.a[0].Kind == format.Object {return in.call(ptok.Text, frame, s.a[0], env)}
if roleNames(frame, "In") == nil || (s.prefix != nil && s.op != nil) {in.unknown(s.toks(), fmt.Sprintf("— «%s» интерпретирует «%s { … }»; запись «A %s B» и «%s A» — у фрейма с ролями In", ptok.Text, ptok.Text, ptok.Text, ptok.Text)); return none, nil}
args := format.Value{Kind: format.Array}
for _, side := range []nodus{n.a, n.b} {
	if side == nil {continue}
	v, err := side.run(in, env)
	if err != nil {return none, err}
	args.Items = append(args.Items, v)}
t := *ptok
for depth := 0; depth < 16; depth++ {b, _ := env.find(t.Text); if b == nil || len(b.pred) != 1 || b.pred[0].Kind != format.Term {break}; t = b.pred[0]}
if !format.IsPrepTerm(t.Text) {in.useName(t.Text)}
return in.call(ptok.Text, frame, args, env) }
// useName: фрейм с телом — в списке интерпретировавших
func (in *Interp) useName(name string) {
for _, n := range in.Used {if n == name {return}}
in.Used = append(in.Used, name) }
