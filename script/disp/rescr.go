// epi/script/disp/rescr.go
// rescr: интерпретатор переписывания — «rescr Фрейм [ предикация ]»: предикация как данные сопоставляется с образцами тела фрейма (9.4, 9.5)
package disp
import ("fmt"; "strings"; "epi/script/format")
// rescr: правило тела «образец -> замена» по порядку, срабатывает первое совпавшее; место образца — роль фрейма «Фрейм.Роль»:
// роль In — одно значение, роль Conseq — последовательность (в том числе пустая), роль дважды — одно и то же;
// терм без пометки — буквально; результат — замена блоком [ … ]; не совпало — вопрос, у фрейма с Idem : @true — предикация как есть;
// Iterum : @true — переписывать снова до нормальной формы (ни одно правило не подошло), Agit : @true — выполнить результат в контексте вызова (opBlock);
// предикация из одной группы ( … ) — её содержимое
func (in *Interp) rescr(n *prepNode, env *Env, out *format.Value) (bool, error) {
s := n.s
*out = none
fail := func(why string) (bool, error) {in.unknown(s.toks(), "— rescr: "+strings.TrimPrefix(why, "— ")); return false, nil}
if s.prefix == nil || s.op != nil || len(s.a) != 2 || s.a[0].Kind != format.Term || s.a[1].Kind != format.Array {return fail("пишется «rescr Фрейм [ предикация ]»")}
name := s.a[0].Text
b, _ := env.findFrame(name)
if b == nil || len(b.pred) != 1 || b.pred[0].Kind != format.Array {return fail("— у «" + name + "» нет тела с правилами")}
flag := func(k string) bool {pb := b.params.held(format.Key(k)); return pb != nil && len(pb.pred) == 1 && pb.pred[0].Kind == format.Literal && pb.pred[0].Text == "@true"}
_, fr := in.prepOf("rescr")
cur, done, err := in.rewrite(name, b, s.a[1].Items)
if err != nil {return false, err}
if !done {
	if !flag("Idem") {return fail(fmt.Sprintf("— ни одно правило «%s» не подошло к %s", name, format.Canon([]format.Value{s.a[1]})))}
	cur = s.a[1].Items}
if fr != nil {in.use(fr)}
if flag("Agit") {return in.evalVals(cur, env, out)}
*out = format.Value{Kind: format.Array, Items: cur}; return false, nil }
// unwrap: слот из одной группы ( … ) — её содержимое: скобки только группируют слот
func unwrap(vs []format.Value) []format.Value {
if len(vs) == 1 && vs[0].Kind == format.Expr {return vs[0].Items}; return vs }
// match: образец pat против значений vs с перебором длины последовательностей; bind — связанные роли
func match(pat, vs []format.Value, bind map[string][]format.Value, role func(format.Value) (string, bool, bool)) bool {
if len(pat) == 0 {return len(vs) == 0}
p := pat[0]
if k, seq, ok := role(p); ok {
	if got, done := bind[k]; done {
		if len(got) > len(vs) || !aequa(got, vs[:len(got)]) {return false}; return match(pat[1:], vs[len(got):], bind, role)}
	lo, hi := 1, 1
	if seq {lo, hi = 0, len(vs)}
	for n := lo; n <= hi && n <= len(vs); n++ {
		bind[k] = vs[:n]
		if match(pat[1:], vs[n:], bind, role) {return true}}
	delete(bind, k); return false}
if len(vs) == 0 {return false}
v := vs[0]
switch p.Kind {
case format.Array, format.Object, format.Expr:
	if v.Kind != p.Kind {return false}
	saved := map[string][]format.Value{}
	for k, x := range bind {saved[k] = x}
	if !match(p.Items, v.Items, bind, role) {for k := range bind {if _, ok := saved[k]; !ok {delete(bind, k)}}; return false}
default:
	if !aequa([]format.Value{p}, []format.Value{v}) {return false}}
return match(pat[1:], vs[1:], bind, role) }
// aequa: значения равны — термы без учёта регистра (кроме первой литеры), остальное — каноническим текстом
func aequa(a, b []format.Value) bool {
if len(a) != len(b) {return false}
for i := range a {
	if (a[i].Kind == format.Term || a[i].Kind == format.Field) && a[i].Kind == b[i].Kind {if !format.SameTerm(a[i].Text, b[i].Text) {return false}; continue}
	if format.Canon(a[i:i+1]) != format.Canon(b[i:i+1]) {return false}}; return true }
// subst: замена — роли заменяются связанными значениями, последовательность вставляется на место роли
func subst(vs []format.Value, bind map[string][]format.Value, role func(format.Value) (string, bool, bool)) []format.Value {
var out []format.Value
for _, v := range vs {
	if k, _, ok := role(v); ok {if got, done := bind[k]; done {out = append(out, got...); continue}}
	if v.Kind == format.Array || v.Kind == format.Object || v.Kind == format.Expr {v.Items = subst(v.Items, bind, role)}
	out = append(out, v)}; return out }
// rewrite: правила тела фрейма name к значениям vs — первое совпавшее; у фрейма с Iterum : @true — снова до нормальной формы; done — хоть одно подошло
func (in *Interp) rewrite(name string, b *binding, vs []format.Value) ([]format.Value, bool, error) {
vars := map[string]bool{}
for _, r := range roleNames(b, "In") {vars[format.Key(r)] = false}
for _, r := range roleNames(b, "Conseq") {vars[format.Key(r)] = true}
role := func(v format.Value) (string, bool, bool) {
	if v.Kind != format.Field {return "", false, false}
	f, r, ok := strings.Cut(v.Text, ".")
	if !ok || !format.SameTerm(f, name) {return "", false, false}
	seq, ok := vars[format.Key(r)]; return format.Key(r), seq, ok}
once := func(vs []format.Value) ([]format.Value, bool, error) {
	for _, seg := range segments(b.pred[0].Items) {
		if err := in.step(); err != nil {return nil, false, err}
		i := 0
		for i < len(seg) && !isModel(seg[i]) {i++}
		if i == len(seg) {continue}
		bind := map[string][]format.Value{}
		if match(unwrap(seg[:i]), unwrap(vs), bind, role) {return subst(unwrap(seg[i+1:]), bind, role), true, nil}}; return vs, false, nil}
pb := b.params.held("Iterum")
again := pb != nil && len(pb.pred) == 1 && pb.pred[0].Kind == format.Literal && pb.pred[0].Text == "@true"
cur, done, err := once(vs)
if err != nil || !done {return cur, done, err}
for more := true; more && again; {if cur, more, err = once(cur); err != nil {return nil, false, err}}; return cur, true, nil }
// forma: предикация seg с препозицией, у которой нет интерпретатора, — правила фрейма, объявившего её в Forma : [ … ];
// результат (cur) выполняется (opBlock); ok — правило подошло; препозицию объявили два фрейма — ошибка (фреймы контекста смотрятся по алфавиту)
func (in *Interp) forma(seg []format.Value, env *Env) ([]format.Value, bool, error) {
for _, t := range seg {
	if t.Kind != format.Term || !format.IsPrepTerm(t.Text) || in.Raw[t.Text] != nil {continue}
	if _, f := in.prepOf(t.Text); f != nil {continue}
	if sym, fr, _ := resolve(t, env); fr != nil || sym != t.Text {continue}
	if b, _ := env.find(t.Text); b != nil {continue}
	var name string
	var fb *binding
	for e := env; e != nil; e = e.parent {
		for _, k := range e.sorted() {
			b, _ := e.own(k)
			pb := b.params.held("Forma")
			if pb == nil || len(pb.pred) != 1 || pb.pred[0].Kind != format.Array || len(b.pred) != 1 || b.pred[0].Kind != format.Array {continue}
			for _, p := range pb.pred[0].Items {
				if p.Text != t.Text {continue}
				if fb != nil && fb != b {return nil, false, fmt.Errorf("препозицию «%s» объявили в Forma два фрейма: %s и %s", t.Text, name, k)}
				name, fb = k, b}}}
	if fb == nil {continue}
	cur, done, err := in.rewrite(name, fb, seg)
	if err != nil || !done {return nil, false, err}
	in.use(&Frame{Name: name}); return cur, true, nil}
return nil, false, nil }
