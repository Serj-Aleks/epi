// epi/script/disp/exmpl.go
// exmpl: интерпретатор шаблонов в тексте — шаблон строкой в записи Go (RE2), удобнее длинной строкой ''…'' (без экранирования): analg, total, vecsl
package disp
import ("fmt"; "regexp"; "epi/script/format")
// pattern: шаблон из строки; ошибка записи — не распознано
func pattern(v *format.Value) (*regexp.Regexp, bool) {
s, ok := text(v)
if !ok {return nil, false}; return compiled(s) }
// compiled: шаблон, разобранный один раз (patterns)
func compiled(s string) (*regexp.Regexp, bool) {
if re, ok := patterns.Load(s); ok {return re.(*regexp.Regexp), true}
re, err := regexp.Compile(s)
if err != nil {return nil, false}
patterns.Store(s, re); return re, true }
// exmplFrame: фрейм exmpl; S analg P — вся строка подходит под шаблон (флаг); S total P — все вхождения, каждое — список [ вхождение группа … ], нет — []; vecsl — в vecsl
func exmplFrame() *Frame {
k := map[string]Prep{
	"analg": func(a, b *format.Value) (format.Value, bool) {
		s, ok := text(a)
		p, okb := text(b)
		if !ok || !okb {return none, false}
		whole, okw := compiled(`^(?:` + p + `)$`)
		if !okw {return none, false}; return flag(whole.MatchString(s)), true},
	"total": func(a, b *format.Value) (format.Value, bool) {
		s, ok := text(a)
		re, okb := pattern(b)
		if !ok || !okb {return none, false}
		out := format.Value{Kind: format.Array, Items: []format.Value{}}
		for _, m := range re.FindAllStringSubmatch(s, -1) {out.Items = append(out.Items, strs(m))}; return out, true},
	"vecsl": func(a, b *format.Value) (format.Value, bool) {return none, false},}
return &Frame{Name: "exmpl", Kernel: k} }
// strs: список строк
func strs(ss []string) format.Value {
out := format.Value{Kind: format.Array, Items: []format.Value{}}
for _, s := range ss {out.Items = append(out.Items, format.Value{Kind: format.String, Text: s})}; return out }
// vecsl: «S vecsl [ P R ]» — все вхождения P заменить на R ($1 — группа); «S vecsl [ P Фрейм ]» — каждое вхождение заменить тем, что вернёт фрейм (роли In по порядку — вхождение и группы); запись opVecsl
func (in *Interp) vecsl(n *prepNode, env *Env, out *format.Value) (bool, error) {
if s := n.s; s.prefix != nil || s.op == nil {in.unknown(s.toks(), "— vecsl: пишется «Строка vecsl [ Шаблон Замена ]»"); *out = none; return false, nil}
in.push(opVecsl, env).pn = n; return true, nil }
// kVecsl: ph: 0 — начало, 1 — строка вычислена (va), 2 — пара [ Шаблон Замена ] вычислена, 3 — очередное вхождение (vecslSt.j), 4 — фрейм вернул замену
func (in *Interp) kVecsl(acc *format.Value) error {
ki := len(in.ks) - 1
k := &in.ks[ki]
s := k.pn.s
fail := func(why string) error {in.pop(); in.unknown(s.toks(), "— vecsl: "+why); *acc = none; return nil}
use := func() {if _, fr := in.prepOf("vecsl"); fr != nil {in.use(fr)}}
switch k.ph {
case 0:
	k.ph = 1
	if p, err := in.nodEval(k.pn.a, k.env, acc); err != nil || p {return err}
	k = &in.ks[ki]
	fallthrough
case 1:
	k.va, k.ph = *acc, 2
	if len(s.b) == 1 && s.b[0].Kind == format.Array {*acc = s.b[0]} else if p, err := in.nodEval(in.operandOf(s.b, true), k.env, acc); err != nil || p {return err} else {k = &in.ks[ki]}
	fallthrough
case 2:
	b := *acc
	str, ok := text(&k.va)
	if !ok {return fail("слева нужна строка")}
	if b.Kind != format.Array || len(b.Items) != 2 {return fail("справа нужна пара [ Шаблон Замена ]")}
	re, ok := pattern(&b.Items[0])
	if !ok {return fail("шаблон не читается — запись Go (RE2), удобнее ''…''")}
	if r, ok := text(&b.Items[1]); ok {use(); in.pop(); *acc = format.Value{Kind: format.String, Text: re.ReplaceAllString(str, r)}; return nil}
	if b.Items[1].Kind != format.Term {return fail("замена — строка или имя фрейма")}
	name := b.Items[1].Text
	fb, _ := k.env.findFrame(name)
	if fb == nil || len(roleNames(fb, "In")) == 0 {return fail("«" + name + "» — нужен фрейм с ролями In: вхождение и группы")}
	k.aux, k.ph = &vecslSt{str: str, name: name, fb: fb, ix: re.FindAllStringSubmatchIndex(str, -1), n: len(roleNames(fb, "In"))}, 3
case 4:
	st := k.aux.(*vecslSt)
	t, ok := text(acc)
	if !ok {return fmt.Errorf("vecsl: «%s» вернул не строку: %s — замена должна быть строкой", st.name, acc.String())}
	ix := st.ix[st.j]
	st.out.WriteString(st.str[st.last:ix[0]] + t)
	st.last, st.j = ix[1], st.j+1}
st := k.aux.(*vecslSt)
if st.j < len(st.ix) {
	ix := st.ix[st.j]
	var g []string
	for i := 0; i < len(ix); i += 2 {if ix[i] < 0 {g = append(g, "")} else {g = append(g, st.str[ix[i]:ix[i+1]])}}
	if len(g) > st.n {g = g[:st.n]}
	k.ph = 4
	in.pushCall(st.name, st.fb, strs(g), k.env); return nil}
st.out.WriteString(st.str[st.last:])
in.use(&Frame{Name: st.name})
use(); in.pop(); *acc = format.Value{Kind: format.String, Text: st.out.String()}; return nil }
