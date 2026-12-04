```
// kDef: «Фрейм.Параметр : ( … )» — блок вычислен, значение в параметр
func (in *Interp) kDef(acc *format.Value) error {
k := &in.ks[len(in.ks)-1]
if k.ph == 0 {k.ph = 1; in.pushBlock(k.dn.now, k.env); return nil}
v := *acc
*acc = none
in.pop(); return in.store(k.dn, v, nil, k.env) }
```
[[Interp]] [[None]] [[Pop]] [[PushBlock]] [[Store]] [[Value]]
