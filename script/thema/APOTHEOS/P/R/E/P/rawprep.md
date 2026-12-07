```
// rawPrep: препозиция с операндом без вычисления (Raw: nexus, qwest …) — в начале, с одним операндом
func (in *Interp) rawPrep(n *prepNode, sym string) (format.Value, error) {
s := n.s
if s.prefix == nil || s.op != nil || len(s.a) != 1 {in.unknown(s.toks(), "— «"+sym+"» пишется в начале с одним операндом"); return none, nil}
v, ok := in.Raw[sym](s.a[0])
if err := in.RawErr; !ok && err != nil {in.RawErr = nil; return none, err}
if !ok {in.unknown(s.toks(), "— «"+sym+"» не интерпретирует такой операнд"); return none, nil}
if len(n.kc) > 0 {in.use(n.kc[0].f)}; return v, nil }
```
[[Interp]] [[None]] [[PrepNode]] [[Toks]] [[Unknown]] [[Use]] [[Value]]
