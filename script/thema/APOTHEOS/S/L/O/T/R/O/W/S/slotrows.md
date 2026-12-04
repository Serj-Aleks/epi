```
// SlotRows: модели тела для линзы — по Corpus, затем модели с индексом не по Corpus и не параметры (слева не имя), последней — сама Corpus
func SlotRows(ms []Model) []Model {
body, cm := CorpusOf(ms)
out := make([]Model, len(body))
var rest []Model
for _, m := range ms {
	if j, ok := body[m.G]; ok && m.G != "" {out[j] = m; continue}
	if l, _, err := m.slots(); m.G != "" && (err != nil || !isName(l)) {rest = append(rest, m)}}
out = append(out, rest...)
if cm != nil {out = append(out, *cm)}; return out }
```
[[CorpusOf]] [[IsName]] [[Model]] [[Slots]]
