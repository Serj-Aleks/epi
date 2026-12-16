```
// kern: интерпретатор символа на вычисленных операндах (a — nil у препозиции в начале) — динамическая диспетчеризация:
// цепочка фреймов, объявивших препозицию, по порядку; отвечает первый, принявший операнды; отказ с причиной (RawErr) — ошибка, цепочка не продолжается
func (in *Interp) kern(n *prepNode, a *format.Value, b format.Value) (format.Value, error) {
if len(n.kc) == 0 {in.unknown(n.s.toks(), fmt.Sprintf("— нет интерпретатора препозиции «%s»", n.ptok().Text)); return none, nil}
vs := []format.Value{b}
if a != nil {vs = []format.Value{*a, b}}
v, ok, err := in.kernTent(n.kc, vs)
if ok || err != nil {return v, err}
names := make([]string, len(n.kc))
for i, r := range n.kc {names[i] = r.f.Name}
in.unknown(n.s.toks(), fmt.Sprintf("— «%s» (%s) не интерпретирует такие аргументы", n.ptok().Text, strings.Join(names, ", "))); return none, nil }
```
[[Interp]] [[KernTent]] [[None]] [[PrepNode]] [[Ptok]] [[Toks]] [[Unknown]] [[Value]]
