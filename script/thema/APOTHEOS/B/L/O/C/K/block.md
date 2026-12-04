```
// block: блок узлами (nodus.go); значение-данные — сразу, одним шагом
func (in *Interp) block(vs []format.Value, env *Env) (format.Value, bool, error) {
if len(vs) == 1 && datum(vs[0]) {
	err := in.step()
	if err == nil && in.pendAt() {err = in.askAt(&vs[0])}
	return vs[0], false, err}
return in.runBlock(in.blockOf(vs), env) }
```
[[AskAt]] [[BlockOf]] [[Datum]] [[Env]] [[Interp]] [[PendAt]] [[RunBlock]] [[Step]] [[Value]]