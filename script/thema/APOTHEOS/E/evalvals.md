```
// evalVals: блок как block — значение-данные сразу (одним шагом), иначе запись; true — запись положена
func (in *Interp) evalVals(vs []format.Value, env *Env, out *format.Value) (bool, error) {
if len(vs) == 1 && datum(vs[0]) {*out = vs[0]; return false, in.step()}
in.pushBlock(in.blockOf(vs), env); return true, nil }
```
[[BlockOf]] [[Datum]] [[Env]] [[Interp]] [[PushBlock]] [[Step]] [[Value]]