// epi/script/disp/frams.go
// frams: фреймы — аппликация и вызов (роли In, результат Ex), параметры «Фрейм.Параметр», синонимы
package disp
import ("errors"; "fmt"; "slices"; "sort"; "strings"; "unicode"; "epi/script/format")
// call: экземпляр фрейма — контекст, дочерний к описанию; аргументы «Ключ : предикация» интерпретируются в контексте вызова, ( ) — сейчас (9.3, рекурсия);
// аргумент — и имя в теле, и параметр фрейма на время вызова; у фрейма с In или Ex все его параметры живут на время вызова и в файл не пишутся; In — роли входа:
// позиционный вызов «Фрейм [ 2 10 ]» по их порядку, неподанная роль — параметр фрейма по умолчанию; ошибка с подсказкой:
// в In не имя роли, значений больше, чем ролей, у роли нет ни значения, ни умолчания;
// результат — Ex: термин — значение этого параметра (функция), блок — блок параметров выхода (процедура); без Ex — последняя импликация
func (in *Interp) call(name string, frame *binding, args format.Value, env *Env) (format.Value, error) {
base := len(in.ks)
in.pushCall(name, frame, args, env)
return in.loop(base) }
// pushCall: вызов фрейма — запись opCall
func (in *Interp) pushCall(name string, frame *binding, args format.Value, env *Env) {
k := in.push(opCall, env)
k.name, k.fr, k.va, k.local, k.keep, k.olds, k.vacant = name, frame, args, false, nil, nil, false }
// kCall: вызов фрейма (call) по частям; ph: 0 — вход (проверка, роли, ячейки), 1 — очередной аргумент (i), 6 — аргумент ( ) вычислен,
// 2 — тело выполнено, 3 — Ex-термин вычислен, 4 — очередное имя Ex-блока (i), 5 — оно вычислено; выход — exit
func (in *Interp) kCall(acc *format.Value) error {
ki := len(in.ks) - 1
k := &in.ks[ki]
frame := k.fr
ps := frame.ps()
for {
	switch k.ph {
	case 0:
		inb := ps.held("In")
		roles, rkeys := ps.rolesOf(inb)
		es, pos := k.va.Entries(), 0
		if k.va.Kind == format.Array {pos = min(len(k.va.Items), len(roles))}
		if err := in.callCheck(k.name, ps, inb, roles, rkeys, k.va, es, pos); err != nil {return err}
		k.inst = NewEnv(frame.env)
		for j := range roles {if pb := ps.held(rkeys[j]); pb != nil {pb.kept = true; k.inst.place(rkeys[j], pb)}}
		if inb != nil || ps.held("Ex") != nil {
			k.local, k.mark, k.cnt = true, len(in.stack), len(ps.cells)
			in.stack = append(in.stack, ps.cells...)
			for _, c := range ps.cells {if c != nil {c.kept = true}}
			frame.depth++}
		k.es, k.bs, k.ph = es, make([]binding, len(es)+pos), 1
	case 1, 6:
		if k.i < len(k.bs) {
			key, val := k.argum(ps)
			b := &k.bs[k.i]
			b.pred, b.env, b.kept = val, k.env, true
			if k.ph == 6 {b.one[0] = *acc; b.pred = b.one[:]} else if len(val) == 1 && val[0].Kind == format.Expr {
				k.ph = 6
				if p, err := in.nodEval(in.operandOf(val, false), k.env, acc); err != nil || p {return err}
				k = &in.ks[ki]; continue}
			if !k.local && !slices.Contains(k.keep, key) {o := ps.held(key); if o != nil {o.kept = true}; k.keep, k.olds = append(k.keep, key), append(k.olds, o)}
			k.inst.place(key, b); ps.fill(key, b)
			k.i, k.ph = k.i+1, 1; continue}
		if err := in.step(); err != nil {return err}
		k.ph, in.vacant = 2, false
		if p, err := in.evalVals(frame.pred[0].Items, k.inst, acc); err != nil || p {return err}
		k = &in.ks[ki]
	case 2:
		k.vacant = in.vacant
		if pb := ps.held("Ex"); pb != nil && len(pb.pred) == 1 && pb.pred[0].Kind == format.Term {
			xb := ps.held(format.Key(pb.pred[0].Text))
			if xb == nil {*acc = none; in.exit(k); in.pop(); return nil}
			k.ph = 3
			if p, err := in.evalVals(xb.pred, xb.env, acc); err != nil || p {return err}
			k = &in.ks[ki]; continue}
		if roleNames(frame, "Ex") == nil {in.exit(k); in.pop(); return nil}
		k.res, k.i, k.ph = format.Value{Kind: format.Object, Items: []format.Value{}}, 0, 4
	case 3: in.exit(k); in.pop(); return nil
	case 4, 5:
		ex := roleNames(frame, "Ex")
		if k.ph == 5 {k.res.Items = append(k.res.Items, format.Value{Kind: format.Term, Text: ex[k.i]}, format.Value{Kind: format.Op, Text: ":"}, *acc); k.i, k.ph = k.i+1, 4}
		if k.i >= len(ex) {*acc = k.res; in.exit(k); in.pop(); return nil}
		k.ph = 5
		if pb := ps.held(format.Key(ex[k.i])); pb == nil {*acc = none} else if p, err := in.evalVals(pb.pred, pb.env, acc); err != nil || p {return err}
		k = &in.ks[ki]}} }
// argum: аргумент вызова номер i — ключ и предикация: сначала «Ключ : …», затем позиционные по ролям In
func (k *kont) argum(ps *pset) (string, []format.Value) {
if k.i < len(k.es) {e := k.es[k.i]; return format.Key(e.Key.Text), e.Value}
r := k.i - len(k.es)
_, rkeys := ps.rolesOf(ps.held("In")); return rkeys[r], k.va.Items[r : r+1] }
// callCheck: ошибки вызова — в In не роли, значений больше ролей, у роли нет значения
func (in *Interp) callCheck(name string, ps *pset, inb *binding, roles, rkeys []string, args format.Value, es []format.Entry, pos int) error {
if ps.bad {return fmt.Errorf("%s.In : %s — в In имена ролей с прописной, а не значения; значение подаётся при вызове: %s [ … ]", name, format.Canon(inb.pred), name)}
if args.Kind == format.Array && len(args.Items) > len(roles) {return fmt.Errorf("%s: подано значений %d, ролей %d (%s.In : [ %s ])", name, len(args.Items), len(roles), name, strings.Join(roles, " "))}
for j, r := range roles {
	given := ps.held(rkeys[j]) != nil
	for _, e := range es {given = given || format.SameTerm(e.Key.Text, r)}
	for i := 0; i < pos && !given; i++ {given = rkeys[i] == rkeys[j]}
	if !given {return fmt.Errorf("%s: нет значения роли %s — подайте при вызове: %s [ %s ], или задайте по умолчанию: %s.%s : …", name, r, name, strings.Join(roles, " "), name, r)}}; return nil }
// exit: выход из вызова — ячейки фрейма как до вызова
func (in *Interp) exit(k *kont) {
ps := k.fr.ps()
in.stop = k.vacant
if k.local {ps.cells = append(ps.cells[:0], in.stack[k.mark:k.mark+k.cnt]...); in.stack = in.stack[:k.mark]; k.fr.depth--; return}
for i, key := range k.keep {ps.cells[ps.idx[key]] = k.olds[i]} }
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
// splitField: «Фрейм.Параметр» → фрейм и параметр, оба с прописной; параметр «l-OOT» / «r-OOT» — слот модели по индексу (ModelSlot)
func splitField(t string) (frame, param string, ok bool) {
f, p, ok := strings.Cut(t, ".")
if !ok || strings.Contains(p, ".") || format.IsPrepTerm(f) || format.IsPrepTerm(p) && !slotKey.MatchString(p) {return "", "", false}; return f, p, true }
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
