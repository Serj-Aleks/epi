```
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
```
[[Interp]] [[NodEval]] [[OperandOf]] [[Pop]] [[PrepOf]] [[Use]] [[Value]]