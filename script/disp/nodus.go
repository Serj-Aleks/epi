// epi/script/disp/nodus.go
// nodus: новое ядро выполнения — блок разбирается в узлы один раз; узел помнит найденное (связь имени, препозицию, ячейку параметра),
// пока версия определений та же; чего узлы ещё не умеют, выполняет прежний путь (evalSlot, evalOperand, apply, param, recur)
package disp
import ("fmt"; "strconv"; "epi/script/format")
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
// slotOf: слот — определение параметра, операнд или препозиция; остальное — прежним путём
func (in *Interp) slotOf(s *slot, right bool) nodus {
if s.def != nil {if d := in.defOf(s); d != nil {return d}; return &oldNode{s: s, right: right}}
if s.op == nil && s.prefix == nil {return in.operandOf(s.a, right)}
ptok := s.op
if s.prefix != nil {ptok = s.prefix}
n := &prepNode{s: s, right: right, key: format.Key(ptok.Text), fixed: ptok.Kind == format.Op, sym: ptok.Text}
if len(s.a) > 0 {n.a = in.operandOf(s.a, false)}
if s.op != nil && len(s.b) > 0 {n.b = in.operandOf(s.b, false)}
if ptok.Text == "recur" {n.rec = in.recurOf(s)}; return n }
// operandOf: операнд — ( ) вычисляется, [ ] правым слотом — блок, иначе данные; терм — аппликация, поле — параметр
func (in *Interp) operandOf(a []format.Value, right bool) nodus {
switch v := a[0]; v.Kind {
case format.Expr: return &exprNode{b: in.blockOf(v.Items)}
case format.Array:
	if right {return &exprNode{b: in.blockOf(v.Items), arr: true}}; return litNode{v}
case format.LitTerm, format.GetTerm: return &oldNode{ops: a, right: right}
case format.Term: return &applyNode{a: a, key: format.Key(v.Text)}
case format.Field:
	f, p, ok := splitField(v.Text)
	if !ok {return &oldNode{ops: a, right: right}}
	return &paramNode{a: a, fk: format.Key(f), pk: format.Key(p)}
default: return litNode{v}} }
// defOf: узел определения «Фрейм.Параметр : …»; другое определение — nil (прежним путём)
func (in *Interp) defOf(s *slot) *defNode {
if s.alias || s.def.Kind != format.Field {return nil}
f, p, ok := splitField(s.def.Text)
if !ok {return nil}
if s.val == nil {d := *s; d.def = nil; s.val = d.toks()}
d := &defNode{s: s, frame: f, param: p, fk: format.Key(f), pk: format.Key(p)}
if len(s.val) == 1 && s.val[0].Kind == format.Expr {d.now = in.blockOf(s.val[0].Items)}; return d }
// recurOf: узел recur; запись не по форме — nil (прежним путём, с вопросом)
func (in *Interp) recurOf(s *slot) *recurNode {
if s.prefix == nil || s.op != nil || len(s.a) != 1 || s.a[0].Kind != format.Object {return nil}
var src, as, corpus []format.Value
for _, e := range s.a[0].Entries() {
	switch format.Key(e.Key.Text) {
	case "In": src = e.Value
	case "As": as = e.Value
	case "Corpus": corpus = e.Value}}
if src == nil || len(as) != 1 || as[0].Kind != format.Field || len(corpus) != 1 || corpus[0].Kind != format.Array {return nil}
f, p, ok := splitField(as[0].Text)
if !ok {return nil}
return &recurNode{s: s, src: in.operandOf(src, false), as: defNode{s: &slot{def: &as[0]}, frame: f, param: p, fk: format.Key(f), pk: format.Key(p)}, body: in.blockOf(corpus[0].Items)} }
func (n litNode) run(in *Interp, env *Env) (format.Value, error) { return n.v, nil }
func (n *exprNode) run(in *Interp, env *Env) (format.Value, error) {
if n.arr {env = NewEnv(env)}
r, _, err := in.runBlock(n.b, env); return r, err }
func (n *oldNode) run(in *Interp, env *Env) (format.Value, error) {
if n.s != nil {return in.evalSlot(n.s, env, n.right)}; return in.evalOperand(n.ops, env, n.right) }
// run: фрейм с телом — вызов (в Used — его имя); остальное — прежним путём
func (n *applyNode) run(in *Interp, env *Env) (format.Value, error) {
b := lookup(&n.l, n.key, env)
if b == nil || len(b.pred) != 1 || b.pred[0].Kind != format.Array {return in.apply(n.a, env)}
in.useName(n.a[0].Text)
if len(n.a) == 2 {return in.call(n.a[0].Text, b, n.a[1], env)}; return in.call(n.a[0].Text, b, format.Value{Kind: format.Object}, env) }
// run: параметр из ячейки; нет фрейма или параметра — прежним путём (синоним, вопрос)
func (n *paramNode) run(in *Interp, env *Env) (format.Value, error) {
fb := lookup(&n.l, n.fk, env)
if fb == nil || fb.params == nil {return in.param(n.a, env)}
ps := fb.params
if ps != n.ps {i, ok := ps.idx[n.pk]; if !ok {return in.param(n.a, env)}; n.ps, n.i = ps, i}
if n.i >= len(ps.cells) || ps.cells[n.i] == nil {return in.param(n.a, env)}
pb := ps.cells[n.i]
if len(pb.pred) == 1 && datum(pb.pred[0]) {return pb.pred[0], in.step()}
if &pb.pred[0] != n.lp || len(pb.pred) != n.ln {n.lp, n.ln, n.lb = &pb.pred[0], len(pb.pred), in.blockOf(pb.pred)}
r, _, err := in.runBlock(n.lb, pb.env); return r, err }
// run: определение параметра — как defParam
func (n *defNode) run(in *Interp, env *Env) (format.Value, error) {
if n.now == nil {return none, in.store(n, none, n.s.val, env)}
v, _, err := in.runBlock(n.now, env)
if err != nil {return none, err}
return none, in.store(n, v, nil, env) }
// store: в параметр узла n — готовое значение v (pred — nil) или живая формула pred; фрейма нет — появляется; номер ячейки запомнен;
// связь в ячейке переписывается на месте, если она не сохранена (kept), в ней не было значения, разбираемого в узлы (solid), и запись не идёт в файл (OnParam)
func (in *Interp) store(n *defNode, v format.Value, pred []format.Value, env *Env) error {
fb := lookup(&n.l, n.fk, env)
if fb == nil {
	fb = &binding{env: env}
	env.set(n.frame, fb)}
ps := fb.ps()
if ps != n.ps {n.ps, n.i = ps, ps.at(n.pk)}
for len(ps.cells) <= n.i {ps.cells = append(ps.cells, nil)}
c, file := ps.cells[n.i], in.OnParam != nil && fb.depth == 0
if c == nil || c.kept || c.solid || file || (pred == nil && !datum(v)) {c = &binding{}; ps.cells[n.i] = c}
c.env = env
if pred == nil {c.one[0], c.pred, c.solid = v, c.one[:], !datum(v)} else {c.pred = pred}
if file {return in.OnParam(n.frame, n.param, c.pred)}; return nil }
// datum: значение — данные, в узлы не разбирается (block отдаёт его сразу)
func datum(v format.Value) bool {
switch v.Kind {case format.Expr, format.LitTerm, format.GetTerm, format.Term, format.Field, format.Op: return false}; return true }
// run: препозиция — найденный символ и интерпретатор; recur — узлом; фрейм, особые препозиции и Raw — прежним путём
func (n *prepNode) run(in *Interp, env *Env) (format.Value, error) {
sym, frame := n.sym, (*binding)(nil)
if !n.fixed {if b := lookup(&n.l, n.key, env); b != nil {sym, frame = resolve(*n.ptok(), env)}}
if frame != nil {return in.evalSlot(n.s, env, n.right)}
if n.kn != len(in.Frames) || n.ksym != sym {
	n.kf, n.kfr = in.prepOf(sym)
	n.kn, n.ksym = len(in.Frames), sym
	switch sym {case "recur", "rescr", "reduc", "order", "vecsl", "mistk", "fixer": n.old = true; default: n.old = in.Raw[sym] != nil}}
if n.old {if sym == "recur" && n.rec != nil {return n.rec.run(in, env)}; return in.evalSlot(n.s, env, n.right)}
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
// run: цикл — как recur: элементы In (блок или 1…N) по очереди в As, тело на каждом шаге; ответ — последнего шага; In не по форме — прежним путём
func (n *recurNode) run(in *Interp, env *Env) (format.Value, error) {
items, err := n.src.run(in, env)
if err != nil {return none, err}
count := -1
if f, integer, isNum := num(&items); isNum {
	if !integer || f < 0 || f > float64(in.Limit) {in.unknown(n.s.toks(), "— recur — In-число: целое от 0 до лимита шагов"); return none, nil}
	count = int(f)} else if items.Kind != format.Array {in.unknown(n.s.toks(), "— recur — In должен быть блоком [ … ], числом или их именем"); return none, nil}
r := none
for i := 0; ; i++ {
	var it format.Value
	if count >= 0 {
		if i >= count {break}
		it = format.Value{Kind: format.Integer, Text: strconv.Itoa(i + 1)}} else {
		if i >= len(items.Items) {break}
		it = items.Items[i]}
	if it.Kind == format.Expr {if it, _, err = in.block(it.Items, env); err != nil {return none, err}}
	if err := in.store(&n.as, it, nil, env); err != nil {return none, err}
	if err := in.step(); err != nil {return none, err}
	if r, _, err = in.runBlock(n.body, env); err != nil {return none, err}}
if n.zn != len(in.Frames) {n.zf, n.zn = in.FrameOf("zycle"), len(in.Frames)}
in.use(n.zf); return r, nil }
// useName: фрейм с телом — в списке интерпретировавших
func (in *Interp) useName(name string) {
for _, n := range in.Used {if n == name {return}}
in.Used = append(in.Used, name) }
