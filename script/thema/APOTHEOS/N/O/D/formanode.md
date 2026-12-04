```
// formaNode: препозиция-терм без интерпретатора — правила Forma фреймов (forma): результат, который выполняется; у всех есть интерпретатор — нет, и это запомнено до смены числа фреймов (kn)
func (in *Interp) formaNode(pn *predNode, env *Env) ([]format.Value, bool, error) {
if pn.kn == len(in.Frames) {return nil, false, nil}
for _, c := range pn.cand {if p, _ := in.prepOf(c); p == nil {return in.forma(pn.seg, env)}}
pn.kn = len(in.Frames); return nil, false, nil }
```
[[Env]] [[Forma]] [[Interp]] [[PredNode]] [[PrepOf]] [[Value]]