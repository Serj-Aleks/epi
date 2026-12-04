```
// kern: интерпретатор символа на вычисленных операндах (a — nil у препозиции в начале)
func (in *Interp) kern(n *prepNode, a *format.Value, b format.Value) (format.Value, error) {
k := len(in.vals)
if a == nil {in.vals = append(in.vals, b)} else {in.vals = append(in.vals, *a, b)}
if n.kf == nil {in.vals = in.vals[:k]; in.unknown(n.s.toks(), fmt.Sprintf("— нет интерпретатора препозиции «%s»", n.ptok().Text)); return none, nil}
var v format.Value
var ok bool
if n.s.prefix != nil {v, ok = n.kf(nil, &in.vals[k])} else {v, ok = n.kf(&in.vals[k], &in.vals[k+1])}
in.vals = in.vals[:k]
if err := in.RawErr; !ok && err != nil {in.RawErr = nil; return none, err}
if !ok {in.unknown(n.s.toks(), fmt.Sprintf("— «%s» (%s) не интерпретирует такие аргументы", n.ptok().Text, n.kfr.Name)); return none, nil}
in.use(n.kfr); return v, nil }
```
[[Interp]] [[None]] [[PrepNode]] [[Ptok]] [[Toks]] [[Unknown]] [[Use]] [[Value]]
