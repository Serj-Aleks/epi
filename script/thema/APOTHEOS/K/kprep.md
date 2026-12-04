```
// kPrep: препозиция символа — операнды по очереди, затем интерпретатор (kern); ph: 0 — начало, 1 — a вычислен, 2 — b вычислен
func (in *Interp) kPrep(acc *format.Value) error {
ki := len(in.ks) - 1
k := &in.ks[ki]
n := k.pn
switch k.ph {
case 0:
	k.ph = 1
	if p, err := in.nodEval(n.a, k.env, acc); err != nil || p {return err}
	k = &in.ks[ki]
	fallthrough
case 1:
	if n.s.prefix != nil {in.pop(); return in.kernAt(n, nil, acc)}
	k.va, k.ph = *acc, 2
	if p, err := in.nodEval(n.b, k.env, acc); err != nil || p {return err}
	k = &in.ks[ki]}
in.pop(); return in.kernAt(n, &k.va, acc) }
```
[[Interp]] [[KernAt]] [[NodEval]] [[Pop]] [[Value]]