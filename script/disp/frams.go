// epi/script/disp/frams.go
// frams: фреймы — аппликация и вызов (роли In, результат Ex), параметры «Фрейм.Параметр», синонимы
package disp
import ("errors"; "fmt"; "sort"; "strings"; "unicode"; "epi/script/format")
// call: экземпляр фрейма — контекст, дочерний к описанию; аргументы «Ключ : предикация» интерпретируются в контексте вызова, ( ) — сейчас (9.3, рекурсия);
// аргумент — и имя в теле, и параметр фрейма на время вызова; у фрейма с In или Ex все его параметры живут на время вызова и в файл не пишутся; In — роли входа:
// позиционный вызов «Фрейм [ 2 10 ]» по их порядку, неподанная роль — параметр фрейма по умолчанию; ошибка с подсказкой:
// в In не имя роли, значений больше, чем ролей, у роли нет ни значения, ни умолчания;
// результат — Ex: термин — значение этого параметра (функция), блок — блок параметров выхода (процедура); без Ex — последняя импликация
func (in *Interp) call(name string, frame *binding, args format.Value, env *Env) (format.Value, error) {
base := len(in.ks)
in.pushCall(name, frame, args, env)
return in.loop(base) }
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
// cellNo: номер ячейки параметра; новое имя — новый номер
func (p *pset) cellNo(k string) int {
i, ok := p.idx[k]
if !ok {i = len(p.idx); p.idx[k] = i}; return i }
// fill: записать параметр в его ячейку
func (p *pset) fill(k string, b *binding) int {
i := p.cellNo(k)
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
