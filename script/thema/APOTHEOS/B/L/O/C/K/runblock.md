```
// runBlock: блок узлами — как block: одно значение — сразу операнд; Forma; модель с истинным левым слотом завершает блок, с ложным — дальше; иначе — последняя
func (in *Interp) runBlock(bn *blockNode, env *Env) (format.Value, bool, error) {
base := len(in.ks)
in.pushBlock(bn, env)
v, err := in.loop(base); return v, false, err }
```
[[BlockNode]] [[Env]] [[Interp]] [[Loop]] [[PushBlock]] [[Value]]