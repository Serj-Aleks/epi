// epi/script/disp/serie.go
// serie: интерпретатор рядов — строка (ряд литер) и список (ряд элементов): dstnz, front, post, elmnt, cnctn, cnvrg, reduc, order;
// строки: index (и в списке), quant, combi, clear, mutnt, divrg; число ↔ текст: nitxt (и дата, время), txnin
package disp
import ("strconv"; "strings"; "unicode/utf8"; "epi/script/format")
// serieOf: ряд значения — литеры строки или элементы списка; str — строка
func serieOf(v *format.Value) (items []format.Value, str bool, ok bool) {
if v == nil {return nil, false, false}
switch v.Kind {
case format.String, format.LongString:
	for _, r := range v.Text {items = append(items, format.Value{Kind: format.String, Text: string(r)})}; return items, true, true
case format.Array: return v.Items, false, true}; return nil, false, false }
// serieVal: ряд как значение — строка или список
func serieVal(items []format.Value, str bool) format.Value {
if !str {return format.Value{Kind: format.Array, Items: append([]format.Value{}, items...)}}
var b strings.Builder
for _, it := range items {b.WriteString(it.Text)}; return format.Value{Kind: format.String, Text: b.String()} }
// serieFrame: фрейм serie; N — целое не меньше 0 (у elmnt — номер с 1), N больше длины — front весь ряд, post пусто, elmnt @none;
// у строки dstnz, front, post, elmnt, cnctn — без разбора на литеры-значения
func serieFrame() *Frame {
count := func(b *format.Value) (int, bool) {f, integer, ok := num(b); return int(f), ok && integer && f >= 0}
cut := func(head bool) Prep {return func(a, b *format.Value) (format.Value, bool) {
		if a != nil && (a.Kind == format.String || a.Kind == format.LongString) {n, ok := count(b); if !ok {return none, false}; i := len(a.Text); for k := range a.Text {if n == 0 {i = k; break}; n--}; if head {return format.Value{Kind: format.String, Text: a.Text[:i]}, true}; return format.Value{Kind: format.String, Text: a.Text[i:]}, true}
		items, str, ok := serieOf(a)
		n, ok2 := count(b)
		if !ok || !ok2 {return none, false}
		n = min(n, len(items))
		if head {return serieVal(items[:n], str), true}; return serieVal(items[n:], str), true}}
k := map[string]Prep{
	"dstnz": func(a, b *format.Value) (format.Value, bool) {
		if a == nil && b != nil && (b.Kind == format.String || b.Kind == format.LongString) {return format.Value{Kind: format.Integer, Text: strconv.Itoa(utf8.RuneCountInString(b.Text))}, true}
		items, _, ok := serieOf(b)
		if a != nil || !ok {return none, false}; return format.Value{Kind: format.Integer, Text: strconv.Itoa(len(items))}, true},
	"front": cut(true),
	"post":  cut(false),
	"elmnt": func(a, b *format.Value) (format.Value, bool) {
		if a != nil && (a.Kind == format.String || a.Kind == format.LongString) {n, ok := count(b); if !ok || n < 1 {return none, false}; for _, r := range a.Text {if n--; n == 0 {return format.Value{Kind: format.String, Text: string(r)}, true}}; return none, true}
		items, _, ok := serieOf(a)
		n, ok2 := count(b)
		if !ok || !ok2 || n < 1 {return none, false}
		if n > len(items) {return none, true}; return items[n-1], true},
	"cnctn": func(a, b *format.Value) (format.Value, bool) {
		if a != nil && b != nil && (a.Kind == format.String || a.Kind == format.LongString) && (b.Kind == format.String || b.Kind == format.LongString) {return format.Value{Kind: format.String, Text: a.Text + b.Text}, true}
		if a != nil && b != nil && a.Kind == format.Array {its := make([]format.Value, 0, len(a.Items)+max(len(b.Items), 1)); its = append(its, a.Items...); if b.Kind == format.Array {its = append(its, b.Items...)} else {its = append(its, *b)}; return format.Value{Kind: format.Array, Items: its}, true}
		x, xs, ok1 := serieOf(a)
		if !ok1 {return none, false}
		if y, ys, ok2 := serieOf(b); ok2 && xs == ys {return serieVal(append(append([]format.Value{}, x...), y...), xs), true}
		if xs || b == nil {return none, false}; return serieVal(append(append([]format.Value{}, x...), *b), false), true},
	"index": func(a, b *format.Value) (format.Value, bool) {
		if a == nil || b == nil {return none, false}
		if a.Kind == format.Array {for i, it := range a.Items {if congr(it, *b) {return format.Value{Kind: format.Integer, Text: strconv.Itoa(i + 1)}, true}}; return format.Value{Kind: format.Integer, Text: "0"}, true}
		s, ok1 := text(a); t, ok2 := text(b)
		if !ok1 || !ok2 {return none, false}
		i := strings.Index(s, t)
		if i >= 0 {i = utf8.RuneCountInString(s[:i]) + 1} else {i = 0}; return format.Value{Kind: format.Integer, Text: strconv.Itoa(i)}, true},
	"quant": func(a, b *format.Value) (format.Value, bool) {
		s, ok1 := text(a); t, ok2 := text(b)
		if !ok1 || !ok2 {return none, false}
		out := format.Value{Kind: format.Array, Items: []format.Value{}}
		for _, p := range strings.Split(s, t) {out.Items = append(out.Items, format.Value{Kind: format.String, Text: p})}; return out, true},
	"combi": func(a, b *format.Value) (format.Value, bool) {
		t, ok := text(b)
		if a == nil || a.Kind != format.Array || !ok {return none, false}
		var ps []string
		for i := range a.Items {p, ok := text(&a.Items[i]); if !ok {return none, false}; ps = append(ps, p)}; return format.Value{Kind: format.String, Text: strings.Join(ps, t)}, true},
	"clear": func(a, b *format.Value) (format.Value, bool) {
		s, ok := text(b)
		if a != nil || !ok {return none, false}; return format.Value{Kind: format.String, Text: strings.TrimSpace(s)}, true},
	"mutnt": func(a, b *format.Value) (format.Value, bool) {
		s, ok := text(a)
		if !ok || b == nil || b.Kind != format.Array || len(b.Items) != 2 {return none, false}
		o, ok1 := text(&b.Items[0]); n, ok2 := text(&b.Items[1])
		if !ok1 || !ok2 || o == "" {return none, false}; return format.Value{Kind: format.String, Text: strings.ReplaceAll(s, o, n)}, true},
	"divrg": func(a, b *format.Value) (format.Value, bool) {
		s, ok := text(b)
		if a != nil || !ok {return none, false}; return format.Value{Kind: format.String, Text: strings.ToUpper(s)}, true},
	"nitxt": func(a, b *format.Value) (format.Value, bool) {
		if a != nil || b == nil || (b.Kind != format.Integer && b.Kind != format.Decimal && b.Kind != format.Date && b.Kind != format.Time) {return none, false}; return format.Value{Kind: format.String, Text: b.Text}, true},
	"txnin": func(a, b *format.Value) (format.Value, bool) {
		s, ok := text(b)
		if a != nil || !ok {return none, false}
		s = strings.TrimSpace(s)
		if _, err := strconv.Atoi(s); err == nil {return format.Value{Kind: format.Integer, Text: s}, true}
		if f, err := strconv.ParseFloat(s, 64); err == nil {return format.Value{Kind: format.Decimal, Text: strconv.FormatFloat(f, 'f', -1, 64)}, true}; return none, false},
	"reduc": func(a, b *format.Value) (format.Value, bool) {return none, false},
	"order": func(a, b *format.Value) (format.Value, bool) {return none, false},
	"cnvrg": func(a, b *format.Value) (format.Value, bool) {
		if a != nil || b == nil || (b.Kind != format.String && b.Kind != format.LongString) {return none, false}; return format.Value{Kind: format.String, Text: strings.ToLower(b.Text)}, true},}
return &Frame{Name: "serie", Kernel: k} }
// reduc: «reduc [ … ]» — список из значений элементов блока, каждый вычислен в контексте вызова (как reduce в Ребол) — запись opReduc
func (in *Interp) reduc(n *prepNode, env *Env, out *format.Value) (bool, error) {
if s := n.s; s.prefix == nil || s.op != nil || len(s.a) != 1 || s.a[0].Kind != format.Array {in.unknown(s.toks(), "— reduc пишется «reduc [ … ]»"); *out = none; return false, nil}
k := in.push(opReduc, env)
k.pn, k.res = n, format.Value{Kind: format.Array, Items: []format.Value{}}; return true, nil }
// kReduc: элементы по очереди (i); ph: 0 — очередной, 1 — он вычислен
func (in *Interp) kReduc(acc *format.Value) error {
ki := len(in.ks) - 1
k := &in.ks[ki]
its := k.pn.s.a[0].Items
for {
	if k.ph == 1 {k.res.Items = append(k.res.Items, *acc); k.i, k.ph = k.i+1, 0}
	if k.i >= len(its) {break}
	k.ph = 1
	if p, err := in.nodEval(in.operandOf(its[k.i:k.i+1], false), k.env, acc); err != nil || p {return err}
	k = &in.ks[ki]}
if _, fr := in.prepOf("reduc"); fr != nil {in.use(fr)}
in.pop(); *acc = k.res; return nil }
// order: «L order Фрейм» — список L, упорядоченный фреймом сравнения с двумя ролями In: @true — первый раньше второго;
// порядок равных сохраняется (слияние снизу вверх, sortSt); фрейм дал не флаг — не распознано; запись opOrder
func (in *Interp) order(n *prepNode, env *Env, out *format.Value) (bool, error) {
s := n.s
*out = none
if s.prefix != nil || s.op == nil || len(s.b) != 1 || s.b[0].Kind != format.Term {in.unknown(s.toks(), "— order: пишется «Список order Фрейм»"); return false, nil}
name := s.b[0].Text
fb, _ := env.findFrame(name)
if fb == nil || len(roleNames(fb, "In")) != 2 {in.unknown(s.toks(), "— order: «"+name+"» — нужен фрейм сравнения с двумя ролями In"); return false, nil}
k := in.push(opOrder, env)
k.pn, k.aux = n, &sortSt{name: name, fb: fb}; return true, nil }
// kOrder: ph: 0 — начало, 1 — список вычислен, 2 — слияние: очередное сравнение или конец, 3 — сравнение выполнено (фрейм вызван с [ правый левый ]: @true — правый раньше)
func (in *Interp) kOrder(acc *format.Value) error {
ki := len(in.ks) - 1
k := &in.ks[ki]
st, s := k.aux.(*sortSt), k.pn.s
fail := func(why string) error {in.pop(); in.unknown(s.toks(), "— order: "+why); *acc = none; return nil}
switch k.ph {
case 0:
	k.ph = 1
	if p, err := in.nodEval(k.pn.a, k.env, acc); err != nil || p {return err}
	k = &in.ks[ki]
	fallthrough
case 1:
	if acc.Kind != format.Array {return fail("слева нужен список")}
	st.a, st.b, st.width, k.ph = append([]format.Value{}, acc.Items...), make([]format.Value, len(acc.Items)), 1, 2
case 3:
	if acc.Kind != format.Literal || (acc.Text != "@true" && acc.Text != "@false") {return fail("«" + st.name + "» дал не флаг")}
	if acc.Text == "@true" {st.b[st.o] = st.a[st.j]; st.j++} else {st.b[st.o] = st.a[st.i]; st.i++}
	st.o++}
n := len(st.a)
for {
	if !st.on {
		if st.lo >= n {st.a, st.b, st.width, st.lo = st.b, st.a, st.width*2, 0}
		if st.width >= n {break}
		st.mid, st.hi = min(st.lo+st.width, n), min(st.lo+2*st.width, n)
		st.i, st.j, st.o, st.on = st.lo, st.mid, st.lo, true}
	if st.i < st.mid && st.j < st.hi {
		k.ph = 3
		in.pushCall(st.name, st.fb, format.Value{Kind: format.Array, Items: []format.Value{st.a[st.j], st.a[st.i]}}, k.env); return nil}
	st.o += copy(st.b[st.o:], st.a[st.i:st.mid])
	copy(st.b[st.o:], st.a[st.j:st.hi])
	st.on, st.lo = false, st.lo+2*st.width}
in.use(&Frame{Name: st.name})
if _, fr := in.prepOf("order"); fr != nil {in.use(fr)}
in.pop(); *acc = format.Value{Kind: format.Array, Items: st.a}; return nil }
// text: текст строки (обычной или длинной)
func text(v *format.Value) (string, bool) {
if v == nil || (v.Kind != format.String && v.Kind != format.LongString) {return "", false}; return v.Text, true }
