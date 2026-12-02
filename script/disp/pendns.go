// epi/script/disp/pendns.go
// pendns: снимок машины на вопросе (Snap) и продолжение после перезапуска (Restore, Resume) — стек записей, контексты и связи, до которых он дотягивается;
// корневые контексты (тема) не пишутся — они загружаются заново, связи в них — по имени; значения — каноническим текстом, блоки разбираются заново
package disp
import ("encoding/json"; "errors"; "fmt"; "epi/script/format")
// snapshot: снимок; Envs, Binds, Psets — по номерам; ссылка на контекст: номер, -1 — нет, -2-r — корневой r (r-й предок корня)
type snapshot struct {
	Steps, Allowed, Caveo int
	Used, Unknown        []string
	Pends                []pend
	Acc                  string
	Stack                []int
	Envs                 []snapEnv
	Binds                []snapBind
	Psets                []snapPset
	Ks                   []snapKont}
type snapEnv struct {
	Parent int
	Keys   []string
	Binds  []int}
// snapBind: связь; Root ≥ 0 — связь корневого контекста Root по имени Key (после перезапуска — та, что загружена, или новая)
type snapBind struct {
	Pred         string
	One          bool
	Env, Params  int
	Depth        int
	Kept, Solid  bool
	Root         int
	Key          string}
type snapPset struct {
	Idx   map[string]int
	Cells []int}
// snapKont: запись стека; узел записи не пишется — он в слоте предикации записи-блока под ней (Block — текст блока)
type snapKont struct {
	Op, Ph          uint8
	I, Cnt, Mark    int
	Local           bool
	Env, Inst, Fr   int
	Block, Name     string
	Keep            []string
	Olds            []int
	NBs             int
	Res, Va         string
	Sort            *snapSort
	Vecsl           *snapVecsl}
type snapSort struct {
	Name                   string
	Fb                     int
	A, B                   string
	Width, Lo, Mid, Hi     int
	I, J, O                int
	On                     bool}
type snapVecsl struct {
	Str, Name, Out string
	Fb             int
	Ix             [][]int
	N, Last, J     int}
// snapper: обход графа — номера контекстов, связей и наборов параметров
type snapper struct {
	roots  []*Env
	rootOf map[*binding]struct{ r int; k string }
	envs   map[*Env]int
	binds  map[*binding]int
	psets  map[*pset]int
	s      *snapshot}
// Snap: снимок на вопросе — только пока вопрос задаётся на границе записи (settle) внешней машины; иначе false (вопрос внутри Go-кода)
func (in *Interp) Snap(root *Env) ([]byte, bool) {
if in.at == nil || in.nest != 1 {return nil, false}
for _, p := range in.pends {if p.lvl != 1 {return nil, false}}
w := &snapper{rootOf: map[*binding]struct{ r int; k string }{}, envs: map[*Env]int{}, binds: map[*binding]int{}, psets: map[*pset]int{}, s: &snapshot{}}
for e := root; e != nil; e = e.parent {
	r := len(w.roots)
	w.roots = append(w.roots, e)
	for _, k := range e.sorted() {b, _ := e.own(k); w.rootOf[b] = struct{ r int; k string }{r, k}}}
s := w.s
s.Steps, s.Allowed, s.Caveo, s.Used, s.Unknown, s.Acc = in.steps, in.allowed, in.caveo, in.Used, in.Unknown, canon1(*in.at)
s.Pends = append(s.Pends, in.pends[in.atI:]...)
for _, b := range in.stack {s.Stack = append(s.Stack, w.bind(b))}
for i := range in.ks {
	k := &in.ks[i]
	sk := snapKont{Op: k.op, Ph: k.ph, I: k.i, Cnt: k.cnt, Env: w.env(k.env), Inst: -1, Fr: -1, Res: canon1(k.res), Va: canon1(k.va)}
	switch k.op {
	case opBlock: sk.Block = format.Canon(k.bn.vs)
	case opVia: sk.Fr = w.bind(k.fr)
	case opCall:
		sk.Fr, sk.Name, sk.Local, sk.Mark, sk.Inst, sk.Keep, sk.NBs = w.bind(k.fr), k.name, k.local, k.mark, w.env(k.inst), k.keep, len(k.bs)
		for _, o := range k.olds {sk.Olds = append(sk.Olds, w.bind(o))}
	case opOrder:
		st := k.aux.(*sortSt)
		sk.Sort = &snapSort{Name: st.name, Fb: w.bind(st.fb), A: format.Canon(st.a), B: format.Canon(st.b[:st.o]), Width: st.width, Lo: st.lo, Mid: st.mid, Hi: st.hi, I: st.i, J: st.j, O: st.o, On: st.on}
	case opVecsl:
		if st, ok := k.aux.(*vecslSt); ok && k.ph >= 3 {sk.Vecsl = &snapVecsl{Str: st.str, Name: st.name, Out: st.out.String(), Fb: w.bind(st.fb), Ix: st.ix, N: st.n, Last: st.last, J: st.j}}}
	s.Ks = append(s.Ks, sk)}
b, err := json.Marshal(s)
if err != nil {return nil, false}; return b, true }
// canon1: значение одним каноническим текстом
func canon1(v format.Value) string { return format.Canon([]format.Value{v}) }
// env: номер контекста (корневые — -2-r)
func (w *snapper) env(e *Env) int {
if e == nil {return -1}
for r, x := range w.roots {if x == e {return -2 - r}}
if id, ok := w.envs[e]; ok {return id}
id := len(w.s.Envs)
w.envs[e] = id
w.s.Envs = append(w.s.Envs, snapEnv{})
se := snapEnv{Parent: w.env(e.parent)}
for _, k := range e.sorted() {b, _ := e.own(k); se.Keys, se.Binds = append(se.Keys, k), append(se.Binds, w.bind(b))}
w.s.Envs[id] = se; return id }
// bind: номер связи
func (w *snapper) bind(b *binding) int {
if b == nil {return -1}
if id, ok := w.binds[b]; ok {return id}
id := len(w.s.Binds)
w.binds[b] = id
w.s.Binds = append(w.s.Binds, snapBind{})
sb := snapBind{Pred: format.Canon(b.pred), One: len(b.pred) == 1 && &b.pred[0] == &b.one[0], Depth: b.depth, Kept: b.kept, Solid: b.solid, Root: -1, Params: -1}
if r, ok := w.rootOf[b]; ok {sb.Root, sb.Key = r.r, r.k}
sb.Env = w.env(b.env)
if p := b.params; p != nil {
	if pid, ok := w.psets[p]; ok {sb.Params = pid} else {
		pid = len(w.s.Psets)
		w.psets[p] = pid
		w.s.Psets = append(w.s.Psets, snapPset{})
		sp := snapPset{Idx: map[string]int{}}
		for k, i := range p.idx {sp.Idx[k] = i}
		for _, c := range p.cells {sp.Cells = append(sp.Cells, w.bind(c))}
		w.s.Psets[pid], sb.Params = sp, pid}}
w.s.Binds[id] = sb; return id }
// Restore: машина из снимка; root — корневой контекст темы, загруженной заново; вопрос, который задавался, — снова первым (Resume)
func (in *Interp) Restore(data []byte, root *Env) error {
var s snapshot
if err := json.Unmarshal(data, &s); err != nil {return err}
var roots []*Env
for e := root; e != nil; e = e.parent {roots = append(roots, e)}
envs, binds, psets := make([]*Env, len(s.Envs)), make([]*binding, len(s.Binds)), make([]*pset, len(s.Psets))
for i := range envs {envs[i] = &Env{}}
for i := range psets {psets[i] = &pset{idx: map[string]int{}}}
env := func(id int) (*Env, error) {
	switch {
	case id == -1: return nil, nil
	case id <= -2:
		if -2-id >= len(roots) {return nil, fmt.Errorf("снимок: нет корневого контекста %d", -2-id)}; return roots[-2-id], nil
	case id < len(envs): return envs[id], nil}
	return nil, fmt.Errorf("снимок: нет контекста %d", id)}
bind := func(id int) (*binding, error) {
	if id == -1 {return nil, nil}
	if id < 0 || id >= len(binds) {return nil, fmt.Errorf("снимок: нет связи %d", id)}; return binds[id], nil}
for i, sb := range s.Binds {
	if sb.Root >= 0 {
		if sb.Root >= len(roots) {return fmt.Errorf("снимок: нет корневого контекста %d", sb.Root)}
		if b, ok := roots[sb.Root].own(sb.Key); ok {binds[i] = b; continue}
		binds[i] = &binding{}
		roots[sb.Root].place(sb.Key, binds[i])} else {binds[i] = &binding{}}}
for i, sb := range s.Binds {
	b := binds[i]
	vs, err := format.Parse(sb.Pred)
	if err != nil {return fmt.Errorf("снимок: связь %d: %w", i, err)}
	if b.env, err = env(sb.Env); err != nil {return err}
	b.pred, b.params, b.depth, b.kept, b.solid = vs, nil, sb.Depth, sb.Kept, sb.Solid
	if sb.One && len(vs) == 1 {b.one[0] = vs[0]; b.pred = b.one[:]}
	if sb.Params >= 0 {b.params = psets[sb.Params]}}
for i, sp := range s.Psets {
	p := psets[i]
	for k, x := range sp.Idx {p.idx[k] = x}
	for _, c := range sp.Cells {b, err := bind(c); if err != nil {return err}; p.cells = append(p.cells, b)}}
for i, se := range s.Envs {
	e := envs[i]
	var err error
	if e.parent, err = env(se.Parent); err != nil {return err}
	for j, k := range se.Keys {b, err := bind(se.Binds[j]); if err != nil {return err}; e.place(k, b)}}
in.stack = in.stack[:0]
for _, c := range s.Stack {b, err := bind(c); if err != nil {return err}; in.stack = append(in.stack, b)}
in.ks = in.ks[:0]
for i, sk := range s.Ks {
	k := in.push(sk.Op, nil)
	var err error
	if k.env, err = env(sk.Env); err != nil {return err}
	k.ph, k.i, k.cnt = sk.Ph, sk.I, sk.Cnt
	if k.res, err = parse1(sk.Res); err != nil {return err}
	if k.va, err = parse1(sk.Va); err != nil {return err}
	if sk.Op == opBlock {
		vs, err := format.Parse(sk.Block)
		if err != nil {return fmt.Errorf("снимок: блок %d: %w", i, err)}
		k.bn = in.blockOf(vs); continue}
	if sk.Op == opCall {
		if k.fr, err = bind(sk.Fr); err != nil {return err}
		if k.inst, err = env(sk.Inst); err != nil {return err}
		k.name, k.local, k.mark, k.keep, k.olds, k.bs, k.es = sk.Name, sk.Local, sk.Mark, sk.Keep, nil, make([]binding, sk.NBs), k.va.Entries()
		for _, o := range sk.Olds {b, err := bind(o); if err != nil {return err}; k.olds = append(k.olds, b)}
		continue}
	node, err := in.slotAt(i)
	if err != nil {return err}
	switch sk.Op {
	case opDef:
		dn, ok := node.(*defNode)
		if !ok {return fmt.Errorf("снимок: запись %d — в слоте не определение", i)}
		k.dn = dn; continue}
	pn, ok := node.(*prepNode)
	if !ok {return fmt.Errorf("снимок: запись %d — в слоте не препозиция", i)}
	pn.prep(in, k.env)
	k.pn = pn
	switch sk.Op {
	case opVia: if k.fr, err = bind(sk.Fr); err != nil {return err}
	case opRecur:
		if pn.rec == nil {pn.rec = in.recurOf(pn.s)}
		rn, ok := pn.rec.(*recurNode)
		if !ok {return fmt.Errorf("снимок: запись %d — recur не по форме", i)}
		k.rn = rn
	case opOrder:
		ss := sk.Sort
		if ss == nil {return fmt.Errorf("снимок: запись %d — нет состояния order", i)}
		st := &sortSt{name: ss.Name, width: ss.Width, lo: ss.Lo, mid: ss.Mid, hi: ss.Hi, i: ss.I, j: ss.J, o: ss.O, on: ss.On}
		if st.fb, err = bind(ss.Fb); err != nil {return err}
		if st.a, err = format.Parse(ss.A); err != nil {return err}
		b, err := format.Parse(ss.B)
		if err != nil {return err}
		st.b = make([]format.Value, len(st.a))
		copy(st.b, b)
		k.aux = st
	case opVecsl:
		if sv := sk.Vecsl; sv != nil {
			st := &vecslSt{str: sv.Str, name: sv.Name, ix: sv.Ix, n: sv.N, last: sv.Last, j: sv.J}
			if st.fb, err = bind(sv.Fb); err != nil {return err}
			st.out.WriteString(sv.Out)
			k.aux = st}}}
in.steps, in.allowed, in.caveo, in.Used, in.Unknown = s.Steps, s.Allowed, s.Caveo, s.Used, s.Unknown
in.pends = in.pends[:0]
for _, p := range s.Pends {p.lvl = 1; in.pends = append(in.pends, p)}
in.resume, _ = parse1(s.Acc)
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
// parse1: одно значение из канонического текста
func parse1(t string) (format.Value, error) {
vs, err := format.Parse(t)
if err != nil {return none, err}
if len(vs) != 1 {return none, errors.New("снимок: не одно значение: " + t)}; return vs[0], nil }
// Resume: продолжить восстановленную машину — сначала вопрос, который задавался, затем записи; ответ — значение строки
func (in *Interp) Resume() (format.Value, error) {
acc := in.resume
in.resume = none
return in.loopAt(0, acc) }
