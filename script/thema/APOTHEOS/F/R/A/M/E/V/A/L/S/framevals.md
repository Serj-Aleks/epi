```
// FrameVals: фрейм для интерпретатора значениями, без текста: параметры — ключ и значение (несколько имён — список; у фрейма с телом в живой формуле — formula — короткие имена своего фрейма полные),
// тело — предикации по Corpus (bodyVals); строки файла не склеиваются: у верхних значений строки нет
func FrameVals(frame string, ms []Model) ([]string, [][]format.Value, [][]format.Value, error) {
_, cm := CorpusOf(ms)
var own map[string]bool
if cm != nil {own = ownNames(ms)}
var keys []string
var vals [][]format.Value
for _, m := range outerModels(ms) {
	_, r, err := m.slots()
	if err != nil {return nil, nil, nil, err}
	switch {
	case cm != nil && formula(r) && !format.SameTerm(m.L, "In") && !format.SameTerm(m.L, "Ex"): r = qualify(r, own, frame, false)
	case parsel(r): r = []format.Value{{Kind: format.Array, Items: r}}}
	keys, vals = append(keys, m.L), append(vals, flat(r))}
if cm == nil {return keys, vals, nil, nil}
body, err := bodyVals(frame, ms, own)
return keys, vals, body, err }
```
[[BodyVals]] [[CorpusOf]] [[Flat]] [[Formula]] [[Kind]] [[Model]] [[OuterModels]] [[OwnNames]] [[Parsel]] [[Qualify]] [[SameTerm]] [[Slots]] [[Value]]
