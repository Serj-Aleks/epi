```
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
```
[[Frame]] [[Interp]] [[Kind]] [[NodEval]] [[None]] [[Pop]] [[PrepOf]] [[PushCall]] [[SortSt]] [[Toks]] [[Unknown]] [[Use]] [[Value]]
