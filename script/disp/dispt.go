// epi/script/disp/dispt.go
// Package disp — диспетчер предикаций: предикация читается из дерева ASON, форму задаёт препозиция (имя интерпретатора)
// препозиции — символы (+, >) и термы со строчной, объекты — с прописной, «Ключ : значение» — определение
// нераспознанная предикация — не ошибка, она предлагается к записи в базу
package disp
import ("fmt"; "sort"; "strings"; "epi/script/format")
// Error: текст остановки по лимиту
func (s Stopped) Error() string {return fmt.Sprintf("остановлено пользователем после %d шагов", s.Steps) }
// FrameOf: фрейм-интерпретатор по имени
func (in *Interp) FrameOf(name string) *Frame {
for _, f := range in.Frames {if f.Name == name {return f}}; return nil }
// prepOf: первый интерпретатор символа препозиции и его фрейм (цепочка — prepAll)
func (in *Interp) prepOf(sym string) (Prep, *Frame) {
if c := in.prepAll(sym); len(c) > 0 {return c[0].p, c[0].f}; return nil, nil }
// prepAll: цепочка интерпретаторов символа препозиции — все фреймы, объявившие его, по порядку фреймов (строится заново, когда число фреймов меняется)
func (in *Interp) prepAll(sym string) []kernRef {
if in.prepIdx == nil || in.prepN != len(in.Frames) {
	in.prepIdx, in.prepN = map[string][]kernRef{}, len(in.Frames)
	for _, f := range in.Frames {for k, p := range f.Kernel {in.prepIdx[k] = append(in.prepIdx[k], kernRef{p, f})}}}
return in.prepIdx[sym] }
// use: фрейм в списке интерпретировавших
func (in *Interp) use(f *Frame) {
for _, n := range in.Used {if n == f.Name {return}}
in.Used = append(in.Used, f.Name) }
// New: среда с фреймами-интерпретаторами (имена — пять литер)
func New(limit int, ask func(string) bool) *Interp {
in := &Interp{Frames: baseFrames(), Limit: limit, Ask: ask, allowed: limit}
in.Frames = append(in.Frames, in.scrinFrame()); return in }
// NewEnv: контекст, дочерний к parent
func NewEnv(parent *Env) *Env { return &Env{parent: parent} }
// find: связь имени в иерархии контекстов и её контекст
func (e *Env) find(name string) (*binding, *Env) {
k := format.Key(name)
for c := e; c != nil; c = c.parent {if b, ok := c.own(k); ok {return b, c}}; return nil, nil }
// set: имя, связанное в иерархии контекстов, перевязывается там, новое — в текущем контексте; версия определений растёт (узлы ищут заново)
func (e *Env) set(name string, b *binding) {
k := format.Key(name)
defVer.Add(1)
if _, c := e.find(name); c != nil {c.place(k, b); return}
e.place(k, b) }
// own: связь имени (ключ format.Key) в самом контексте
func (e *Env) own(k string) (*binding, bool) {
for i := 0; i < e.n; i++ {if e.ks[i] == k {return e.bs[i], true}}
b, ok := e.vars[k]; return b, ok }
// place: имя в самом контексте — без поиска по иерархии и без смены версии (set; контекст вызова, пока тело не выполняется)
func (e *Env) place(k string, b *binding) {
for i := 0; i < e.n; i++ {if e.ks[i] == k {e.bs[i] = b; return}}
if _, ok := e.vars[k]; ok || e.n == len(e.ks) {if e.vars == nil {e.vars = map[string]*binding{}}; e.vars[k] = b; return}
e.ks[e.n], e.bs[e.n] = k, b
e.n++ }
// sorted: имена контекста по алфавиту
func (e *Env) sorted() []string {
ns := append([]string(nil), e.ks[:e.n]...)
for k := range e.vars {ns = append(ns, k)}
sort.Strings(ns); return ns }
// Run: прочитать текст и интерпретировать в контексте env (лимит шагов — на одну интерпретацию)
func (in *Interp) Run(text string, env *Env) (format.Value, error) {
in.Used = nil
in.steps, in.allowed = 0, in.Limit
vs, err := format.Parse(text)
if err != nil {return none, err}
v, _, err := in.block(vs, env); return v, err }
// RunVals: Run уже разобранных значений (загрузка фреймов из моделей — без текста)
func (in *Interp) RunVals(vs []format.Value, env *Env) (format.Value, error) {
in.Used = nil
in.steps, in.allowed = 0, in.Limit
v, _, err := in.block(vs, env); return v, err }
// block: блок узлами (nodus.go); значение-данные — сразу, одним шагом
func (in *Interp) block(vs []format.Value, env *Env) (format.Value, bool, error) {
if len(vs) == 1 && datum(vs[0]) {
	err := in.step()
	if err == nil && in.pendAt() {err = in.askAt(&vs[0])}
	return vs[0], false, err}
return in.runBlock(in.blockOf(vs), env) }
// step: шаг интерпретации; лимит исчерпан — вопрос, продолжать ли (отложен до границы записи — askAt; нет Ask — остановка сразу)
func (in *Interp) step() error {
in.steps++
if in.Limit > 0 && in.steps > in.allowed {
	if in.Ask == nil {return Stopped{in.steps - 1}}
	in.allowed += in.Limit
	in.pends = append(in.pends, pend{Q: fmt.Sprintf("исчерпан лимит %d шагов. Продолжать?", in.Limit), Limit: true, N: in.steps - 1, lvl: in.nest})}; return nil }
// unknown: нераспознанная предикация — вопрос «записать?» (отложен до границы записи — askAt) и запись в базу; внутри fixer — ошибка в паре fixer, без вопроса
func (in *Interp) unknown(toks []format.Value, why string) {
text := format.Canon(toks)
if in.caveo > 0 {panic(caught{fmt.Sprintf("предикация «%s» %s", text, why)})}
if in.Ask != nil {in.pends = append(in.pends, pend{Q: fmt.Sprintf("предикация «%s» %s. Записать её?", text, why), Text: text, lvl: in.nest})} }
// pendAt: есть отложенный вопрос этого уровня машины (nest)
func (in *Interp) pendAt() bool { return len(in.pends) > 0 && in.pends[len(in.pends)-1].lvl == in.nest }
// askAt: отложенные вопросы этого уровня — по порядку: «записать?» — да: в базу; лимит — нет: Stopped; на время вопроса снимок доступен (Snap), если уровень внешний
func (in *Interp) askAt(acc *format.Value) error {
i := len(in.pends)
for i > 0 && in.pends[i-1].lvl == in.nest {i--}
for i < len(in.pends) {
	p := in.pends[i]
	in.at, in.atI = acc, i
	yes := in.Ask != nil && in.Ask(p.Q)
	in.at = nil
	in.pends = append(in.pends[:i], in.pends[i+1:]...)
	if p.Limit && !yes {in.pends = in.pends[:i]; return Stopped{p.N}}
	if !p.Limit && yes {in.Unknown = append(in.Unknown, p.Text)}}; return nil }
// Unreadable: текст не прочитан — тоже предикация без обработчика: вопрос «записать?» и запись в базу
func (in *Interp) Unreadable(text string, err error) {
if in.Ask != nil && in.Ask(fmt.Sprintf("предикация «%s» не прочитана: %v. Записать её?", text, err)) {in.Unknown = append(in.Unknown, text)} }
// resolve: препозиция-токен — символ (sym) или фрейм-интерпретатор (frame); определения раскрываются, неопределённый терм — ядра (sin, ln); определение через объект-фрейм — этот фрейм;
// цепочка «п : [ … ]» — её связь (frame) и zep
func resolve(v format.Value, env *Env) (sym string, frame *binding, zep bool) {
for depth := 0; depth < 16; depth++ {
	if v.Kind == format.Op {return v.Text, nil, false}
	b, _ := env.find(v.Text)
	if b == nil && v.Kind == format.Term {return v.Text, nil, false}
	if b == nil || len(b.pred) != 1 {return "", nil, false}
	switch w := b.pred[0]; {
	case w.Kind == format.Array: return "", b, true
	case isPrepTok(w):
		v = w
	case w.Kind == format.Term:
		if fb, _ := env.findFrame(w.Text); fb != nil && len(fb.pred) == 1 && fb.pred[0].Kind == format.Array {return "", fb, false}; return "", nil, false
	default: return "", nil, false}}; return "", nil, false }
// defCheck: определение не параметра — определение препозиции (plus : +, max : Maximum), цепочка (plus : [ Vector + ] — имена фреймов и препозиции), фрейм (Count : [ … ]) — читается; иначе — вопрос «записать?»
func (in *Interp) defCheck(s *slot, env *Env) bool {
toks := s.val
if s.prepDef && len(toks) == 1 && toks[0].Kind == format.Array && !listNorm(toks[0].Items) {in.unknown(s.toks(), fmt.Sprintf("— в цепочке «%s : [ … ]» — имена фреймов с прописной и препозиции: %s : [ Vector + ]", s.def.Text, s.def.Text)); return false}
if format.IsPrepTerm(s.def.Text) && !s.prepDef {in.unknown(s.toks(), fmt.Sprintf("— «%s» со строчной буквы — препозиция, её определяют через препозицию, фрейм или цепочку; объект пишется с прописной: «%s : …»", s.def.Text, upperFirst(s.def.Text))); return false}
if s.def.Kind == format.Field {in.unknown(s.toks(), "— параметр пишется «Фрейм.Параметр», оба с прописной буквы"); return false}
if !format.IsPrepTerm(s.def.Text) && !(len(toks) == 1 && toks[0].Kind == format.Array) {in.unknown(s.toks(), fmt.Sprintf("— «%s» с прописной буквы — фрейм; значение получает параметр фрейма: «%s.A : …»", s.def.Text, s.def.Text)); return false}
return true }
// listNorm: цели цепочки — непусто, каждая — имя фрейма с прописной или препозиция
func listNorm(ts []format.Value) bool {
for _, t := range ts {if !isPrepTok(t) && (t.Kind != format.Term || format.IsPrepTerm(t.Text)) {return false}}; return len(ts) > 0 }
// defBind: имя s.def связывается с toks; определение, ведущее к самому себе (цикл), — ошибка; параметры фрейма при новом теле сохраняются
func (in *Interp) defBind(s *slot, toks []format.Value, env *Env) error {
if s.prepDef && toks[0].Kind != format.Array {
	chain, t := []string{s.def.Text}, toks[0]
	for depth := 0; depth < 64; depth++ {
		chain = append(chain, t.Text)
		if t.Text == s.def.Text || (!format.IsPrepTerm(t.Text) && format.SameTerm(t.Text, s.def.Text)) {return fmt.Errorf("цикл определений: %s — определение препозиции не может вести к самому себе", strings.Join(chain, " → "))}
		b, _ := env.find(t.Text)
		if b == nil || len(b.pred) != 1 || (b.pred[0].Kind != format.Term && b.pred[0].Kind != format.Op) {break}
		t = b.pred[0]}}
nb := &binding{pred: toks, env: env}
if old, _ := env.find(s.def.Text); old != nil && !format.IsPrepTerm(s.def.Text) {nb.params = old.params}
env.set(s.def.Text, nb)
if in.OnFrame != nil && !format.IsPrepTerm(s.def.Text) && len(toks) == 1 && toks[0].Kind == format.Array {in.OnFrame(s.def.Text, toks[0].Items)}
if s.prepDef && in.OnPrepDef != nil {in.OnPrepDef(s.def.Text, format.Canon(toks))}; return nil }
