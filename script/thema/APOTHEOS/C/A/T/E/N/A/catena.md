```
// catena: цепочка «п : [ Фрейм п … ]» — цели по порядку (cnt) на операндах res: фрейм с ролями In — вызов (ph 3), отказ — его тело исчерпано без перехода (refuse);
// препозиция — её интерпретаторы ядра, первый принявший; никто не принял — не распознано; ph 2 — очередная цель
func (in *Interp) catena(acc *format.Value) error {
ki := len(in.ks) - 1
k := &in.ks[ki]
n := k.pn
if k.ph == 3 {if !in.refuse {in.pop(); return nil}; k.cnt, k.ph = k.cnt+1, 2}
ts := k.fr.pred[0].Items
for ; k.cnt < len(ts); k.cnt++ {
	t := ts[k.cnt]
	sym, fb, cat := "", (*binding)(nil), false
	if t.Kind == format.Term && !format.IsPrepTerm(t.Text) {fb, _ = k.env.findFrame(t.Text)} else {sym, fb, cat = resolve(t, k.env)}
	if cat || fb == nil && sym == "" || fb != nil && (len(fb.pred) != 1 || fb.pred[0].Kind != format.Array || roleNames(fb, "In") == nil) {
		in.pop(); in.unknown(n.s.toks(), fmt.Sprintf("— в цепочке «%s» цель «%s» — не фрейм с ролями In и не препозиция", n.ptok().Text, t.Text)); *acc = none; return nil}
	if fb != nil {
		in.useName(t.Text)
		k.ph = 3
		in.pushCall(t.Text, fb, k.res, k.env); return nil}
	v, ok, err := in.kernTry(in.prepAll(sym), k.res.Items)
	if err != nil {in.pop(); return err}
	if ok {in.pop(); *acc = v; return nil}}
in.pop(); in.unknown(n.s.toks(), fmt.Sprintf("— «%s» (%s) не интерпретирует такие аргументы", n.ptok().Text, format.Canon(ts))); *acc = none; return nil }
```
[[Binding]] [[Canon]] [[FindFrame]] [[Interp]] [[IsPrepTerm]] [[KernTry]] [[Kind]] [[None]] [[Pop]] [[PrepAll]] [[Ptok]] [[PushCall]] [[Resolve]] [[RoleNames]] [[Toks]] [[Unknown]] [[UseName]] [[Value]]
