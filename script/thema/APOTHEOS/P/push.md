```
// push: новая запись — место в ks без копирования записи целиком; op, ph, i, env заданы, остальное пишет сама запись до чтения
func (in *Interp) push(op uint8, env *Env) *kont {
if len(in.ks) == cap(in.ks) {in.ks = append(in.ks, kont{})} else {in.ks = in.ks[:len(in.ks)+1]}
k := &in.ks[len(in.ks)-1]
k.op, k.ph, k.i, k.env = op, 0, 0, env; return k }
```
[[Env]] [[Interp]] [[Kont]]