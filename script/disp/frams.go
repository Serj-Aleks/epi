// epi/script/disp/frams.go
// frams: фреймы — аппликация и вызов (роли In, результат Ex), параметры «Фрейм.Параметр», синонимы
package disp
import ("errors"; "fmt"; "slices"; "sort"; "strings"; "unicode"; "epi/script/format")
// apply: аппликация объекта по имени, с аргументами или без; модель «имя -> предикация» интерпретируется при обращении; фрейм с телом отмечается в Used, как интерпретатор
func (in *Interp) apply(a []format.Value, env *Env) (format.Value, error) {
b, _ := env.findFrame(a[0].Text)
if b == nil {in.unknown(a, "— имя не определено"); return none, nil}
if len(b.pred) == 1 && b.pred[0].Kind == format.Array {
	in.use(&Frame{Name: a[0].Text})
	if len(a) == 2 {return in.call(a[0].Text, b, a[1], env)}; return in.call(a[0].Text, b, format.Value{Kind: format.Object}, env)}
if len(b.pred) == 0 {return frameValue(b), nil}
if len(a) == 2 {in.unknown(a, "— «"+a[0].Text+"» не фрейм"); return none, nil}
r, _, err := in.block(b.pred, b.env); return r, err }
// call: экземпляр фрейма — контекст, дочерний к описанию; аргументы «Ключ : предикация» интерпретируются в контексте вызова, ( ) — сейчас (9.3, рекурсия);
// аргумент — и имя в теле, и параметр фрейма на время вызова; у фрейма с In или Ex все его параметры живут на время вызова и в файл не пишутся; In — роли входа:
// позиционный вызов «Фрейм [ 2 10 ]» по их порядку, неподанная роль — параметр фрейма по умолчанию; ошибка с подсказкой:
// в In не имя роли, значений больше, чем ролей, у роли нет ни значения, ни умолчания;
// результат — Ex: термин — значение этого параметра (функция), блок — блок параметров выхода (процедура); без Ex — последняя импликация
func (in *Interp) call(name string, frame *binding, args format.Value, env *Env) (format.Value, error) {
ps := frame.ps()
inb := ps.held("In")
roles, rkeys := ps.rolesOf(inb)
es, pos := args.Entries(), 0
if args.Kind == format.Array {pos = min(len(args.Items), len(roles))}
if ps.bad {return none, fmt.Errorf("%s.In : %s — в In имена ролей с прописной, а не значения; значение подаётся при вызове: %s [ … ]", name, format.Canon(inb.pred), name)}
if args.Kind == format.Array && len(args.Items) > len(roles) {return none, fmt.Errorf("%s: подано значений %d, ролей %d (%s.In : [ %s ])", name, len(args.Items), len(roles), name, strings.Join(roles, " "))}
for j, r := range roles {
	given := ps.held(rkeys[j]) != nil
	for _, e := range es {given = given || format.SameTerm(e.Key.Text, r)}
	for i := 0; i < pos && !given; i++ {given = rkeys[i] == rkeys[j]}
	if !given {return none, fmt.Errorf("%s: нет значения роли %s — подайте при вызове: %s [ %s ], или задайте по умолчанию: %s.%s : …", name, r, name, strings.Join(roles, " "), name, r)}}
inst := NewEnv(frame.env)
for j := range roles {if pb := ps.held(rkeys[j]); pb != nil {pb.kept = true; inst.place(rkeys[j], pb)}}
var keep []string
var olds []*binding
if local := inb != nil || ps.held("Ex") != nil; local {
	mark, n := len(in.stack), len(ps.cells)
	in.stack = append(in.stack, ps.cells...)
	for _, c := range ps.cells {if c != nil {c.kept = true}}
	frame.depth++
	defer func() {ps.cells = append(ps.cells[:0], in.stack[mark:mark+n]...); in.stack = in.stack[:mark]; frame.depth--}()
} else {
	keep = []string{}
	defer func() {for i, k := range keep {ps.cells[ps.idx[k]] = olds[i]}}()}
bs := make([]binding, len(es)+pos) // связи аргументов — одним выделением памяти
bind := func(k string, val []format.Value) error {
	b := &bs[0]
	bs = bs[1:]
	b.pred, b.env, b.kept = val, env, true
	if len(val) == 1 && val[0].Kind == format.Expr {v, err := in.evalOperand(val, env, false); if err != nil {return err}; b.one[0] = v; b.pred = b.one[:]}
	if keep != nil && !slices.Contains(keep, k) {o := ps.held(k); if o != nil {o.kept = true}; keep, olds = append(keep, k), append(olds, o)}
	inst.place(k, b); ps.fill(k, b); return nil}
for _, e := range es {if err := bind(format.Key(e.Key.Text), e.Value); err != nil {return none, err}}
for i := 0; i < pos; i++ {if err := bind(rkeys[i], args.Items[i:i+1]); err != nil {return none, err}}
if err := in.step(); err != nil {return none, err}
r, _, err := in.block(frame.pred[0].Items, inst)
if err != nil {return r, err}
if pb := ps.held("Ex"); pb != nil && len(pb.pred) == 1 && pb.pred[0].Kind == format.Term {
	if xb := ps.held(format.Key(pb.pred[0].Text)); xb != nil {r, _, err = in.block(xb.pred, xb.env); return r, err}; return none, nil}
if ex := roleNames(frame, "Ex"); len(ex) > 0 {
	v := format.Value{Kind: format.Object, Items: []format.Value{}}
	for _, n := range ex {
		x := none
		if pb := ps.held(format.Key(n)); pb != nil {if x, _, err = in.block(pb.pred, pb.env); err != nil {return none, err}}
		v.Items = append(v.Items, format.Value{Kind: format.Term, Text: n}, format.Value{Kind: format.Op, Text: ":"}, x)}; return v, nil}
return r, nil }
// roleNames: имена из параметра key фрейма — блок терминов или один термин (In, Ex)
func roleNames(b *binding, key string) []string {
pb := b.params.held(format.Key(key))
if pb == nil {return nil}
var out []string
for _, v := range pb.pred {
	if v.Kind == format.Term {out = append(out, v.Text)}
	if v.Kind == format.Array {for _, t := range v.Items {if t.Kind == format.Term {out = append(out, t.Text)}}}}; return out }
// ps: параметры фрейма; нет — заводятся
func (b *binding) ps() *pset {
if b.params == nil {b.params = &pset{idx: map[string]int{}}}; return b.params }
// held: параметр по ключу (format.Key); нет — nil
func (p *pset) held(k string) *binding {
if p == nil {return nil}
if i, ok := p.idx[k]; ok && i < len(p.cells) {return p.cells[i]}; return nil }
// at: номер ячейки параметра; новое имя — новый номер
func (p *pset) at(k string) int {
i, ok := p.idx[k]
if !ok {i = len(p.idx); p.idx[k] = i}; return i }
// fill: записать параметр в его ячейку
func (p *pset) fill(k string, b *binding) int {
i := p.at(k)
for len(p.cells) <= i {p.cells = append(p.cells, nil)}
p.cells[i] = b; return i }
// rolesOf: роли In и их ключи — читаются заново, когда связь In другая; bad — в In не имя роли
func (p *pset) rolesOf(inb *binding) ([]string, []string) {
if inb == p.inB {return p.roles, p.rkeys}
p.inB, p.roles, p.rkeys, p.bad = inb, nil, nil, false
for _, v := range inb.pred {its := []format.Value{v}; if v.Kind == format.Array {its = v.Items}
	for _, t := range its {
		if r := []rune(t.Text); t.Kind != format.Term || len(r) == 0 || !unicode.IsUpper(r[0]) {p.bad = true}
		if t.Kind == format.Term {p.roles, p.rkeys = append(p.roles, t.Text), append(p.rkeys, format.Key(t.Text))}}}; return p.roles, p.rkeys }
// upperFirst: первая буква прописная
func upperFirst(s string) string {
r := []rune(s)
if len(r) > 0 {r[0] = unicode.ToUpper(r[0])}; return string(r) }
// caseHint: подсказка — неопределённый терм со строчной читается как препозиция, а имелся в виду, вероятно, объект
func caseHint(toks []format.Value, env *Env) string {
for _, t := range toks {if t.Kind == format.Term && format.IsPrepTerm(t.Text) {if b, _ := env.find(t.Text); b == nil {return fmt.Sprintf(" («%s» со строчной буквы — препозиция; объект пишется с прописной: «%s»)", t.Text, upperFirst(t.Text))}}}; return "" }
// splitField: «Фрейм.Параметр» → фрейм и параметр, оба с прописной
func splitField(t string) (frame, param string, ok bool) {
f, p, ok := strings.Cut(t, ".")
if !ok || strings.Contains(p, ".") || format.IsPrepTerm(f) || format.IsPrepTerm(p) {return "", "", false}; return f, p, true }
// defParam: «Фрейм.Параметр : значение» — связывается без вычисления, ( ) — сейчас; фрейма нет — появляется; пишется в свой фрейм, не в синоним
func (in *Interp) defParam(s *slot, toks []format.Value, env *Env) (format.Value, error) {
frame, param, ok := splitField(s.def.Text)
if !ok {in.unknown(s.toks(), "— параметр пишется «Фрейм.Параметр», оба с прописной буквы"); return none, nil}
b := &binding{pred: toks, env: env}
if len(toks) == 1 && toks[0].Kind == format.Expr {
	v, err := in.evalOperand(toks, env, false)
	if err != nil {return none, err}
	b.one[0] = v
	b.pred = b.one[:]}
fb, _ := env.find(frame)
if fb == nil {
	fb = &binding{env: env}
	env.set(frame, fb)}
fb.ps().fill(format.Key(param), b)
if in.OnParam != nil && fb.depth == 0 {if err := in.OnParam(frame, param, b.pred); err != nil {return none, err}}; return none, nil }
// param: значение «Фрейм.Параметр» — модель параметра интерпретируется при обращении; готовое значение (строка, число, флаг, блок) — сразу, тем же шагом
func (in *Interp) param(a []format.Value, env *Env) (format.Value, error) {
frame, param, ok := splitField(a[0].Text)
if !ok {in.unknown(a, "— параметр пишется «Фрейм.Параметр», оба с прописной буквы"); return none, nil}
fb, _ := env.findFrame(frame)
if fb == nil {in.unknown(a, fmt.Sprintf("— фрейм «%s» не определён", frame)); return none, nil}
pb := fb.params.held(format.Key(param))
if pb == nil {in.unknown(a, fmt.Sprintf("— у фрейма «%s» нет параметра «%s»", frame, param)); return none, nil}
if len(pb.pred) == 1 {switch v := pb.pred[0]; v.Kind {case format.String, format.Integer, format.Decimal, format.Literal, format.Array: return v, in.step()}}
r, _, err := in.block(pb.pred, pb.env); return r, err }
// frameValue: фрейм как значение — объектный блок его параметров
func frameValue(b *binding) format.Value {
var keys []string
if ps := b.params; ps != nil {for k := range ps.idx {if ps.held(k) != nil {keys = append(keys, k)}}}
sort.Strings(keys)
v := format.Value{Kind: format.Object, Items: []format.Value{}}
for _, k := range keys {
	v.Items = append(v.Items, format.Value{Kind: format.Term, Text: k}, format.Value{Kind: format.Op, Text: ":"})
	v.Items = append(v.Items, b.params.held(k).pred...)}; return v }
// findFrame: фрейм по имени или синониму (Alias) и имя самого фрейма; собственное имя важнее синонима
func (e *Env) findFrame(name string) (*binding, string) {
if b, _ := e.find(name); b != nil {return b, name}
for c := e; c != nil; c = c.parent {
	for _, k := range c.sorted() {if b, _ := c.own(k); b.params.held(aliasParam) != nil && hasTerm(b.params.held(aliasParam).pred, name) {return b, k}}}; return nil, name }
// hasTerm: предикация — терм name или блок, где он есть
func hasTerm(pred []format.Value, name string) bool {
for _, v := range pred {
	switch v.Kind {
	case format.Term:
		if format.SameTerm(v.Text, name) {return true}
	case format.Array:
		if hasTerm(v.Items, name) {return true}}}; return false }
// Invoke: вызов фрейма name из ядра (infra) — позиционные аргументы по ролям In, шаги с нуля, вопросов нет: нераспознанное — ошибка
func (in *Interp) Invoke(name string, args []format.Value, env *Env) (v format.Value, err error) {
b, _ := env.findFrame(name)
if b == nil {return none, fmt.Errorf("нет фрейма %s", name)}
in.Used, in.steps, in.allowed = nil, 0, in.Limit
in.caveo++
defer func() {in.caveo--; if r := recover(); r != nil {c, ok := r.(caught); if !ok {panic(r)}; v, err = none, errors.New(c.msg)}}()
return in.call(name, b, format.Value{Kind: format.Array, Items: args}, env) }
