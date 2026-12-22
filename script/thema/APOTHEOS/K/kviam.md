```
// kViam: определение препозиции через фрейм с ролями In — операнды по порядку ролей (res), затем вызов фрейма; ph: 0 — очередной операнд (i), 1 — он вычислен;
// цепочка — 2, 3 (zept)
func (in *Interp) kViam(acc *format.Value) error {
ki := len(in.ks) - 1
k := &in.ks[ki]
n := k.pn
if k.ph >= 2 {return in.zept(acc)}
for {
	if k.ph == 1 {k.res.Items = append(k.res.Items, *acc); k.ph = 0}
	if k.i >= 2 {break}
	side := n.a
	if k.i == 1 {side = n.b}
	k.i++
	if side == nil {continue}
	k.ph = 1
	if p, err := in.nodEval(side, k.env, acc); err != nil || p {return err}
	k = &in.ks[ki]}
if n.zep {k.ph = 2; return in.zept(acc)}
t := *n.ptok()
for depth := 0; depth < 16; depth++ {b, _ := k.env.find(t.Text); if b == nil || len(b.pred) != 1 || b.pred[0].Kind != format.Term {break}; t = b.pred[0]}
if !format.IsPrepTerm(t.Text) {in.useName(t.Text)}
name, frame, args, env := n.ptok().Text, k.fr, k.res, k.env
in.pop(); in.pushCall(name, frame, args, env); return nil }
```
[[Zept]] [[Find]] [[Interp]] [[IsPrepTerm]] [[Kind]] [[NodEval]] [[Pop]] [[Ptok]] [[PushCall]] [[UseName]] [[Value]]
