```
// kern: интерпретатор символа на вычисленных операндах (a — nil у препозиции в начале) — динамическая диспетчеризация:
// цепочка фреймов, объявивших препозицию, по порядку; отвечает первый, принявший операнды; отказ с причиной (RawErr) — ошибка, цепочка не продолжается
func (in *Interp) kern(n *prepNode, a *format.Value, b format.Value) (format.Value, error) {
if len(n.kc) == 0 {in.unknown(n.s.toks(), fmt.Sprintf("— нет интерпретатора препозиции «%s»", n.ptok().Text)); return none, nil}
k := len(in.vals)
if a == nil {in.vals = append(in.vals, b)} else {in.vals = append(in.vals, *a, b)}
for _, r := range n.kc {
	var v format.Value
	var ok bool
	if n.s.prefix != nil {v, ok = r.p(nil, &in.vals[k])} else {v, ok = r.p(&in.vals[k], &in.vals[k+1])}
	if ok {in.vals = in.vals[:k]; in.use(r.f); return v, nil}
	if err := in.RawErr; err != nil {in.vals = in.vals[:k]; in.RawErr = nil; return none, err}}
in.vals = in.vals[:k]
names := make([]string, len(n.kc))
for i, r := range n.kc {names[i] = r.f.Name}
in.unknown(n.s.toks(), fmt.Sprintf("— «%s» (%s) не интерпретирует такие аргументы", n.ptok().Text, strings.Join(names, ", "))); return none, nil }
```
[[Interp]] [[None]] [[PrepNode]] [[Ptok]] [[Toks]] [[Unknown]] [[Use]] [[Value]]
