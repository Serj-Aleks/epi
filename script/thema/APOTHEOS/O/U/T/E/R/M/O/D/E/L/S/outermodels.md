```
// outerModels: модели вне тела (не Corpus и не модели по его списку)
func outerModels(ms []Model) []*Model {
body, cm := CorpusOf(ms)
var out []*Model
for i := range ms {
	m := &ms[i]
	if _, ok := body[m.G]; (ok && m.G != "") || m == cm {continue}
	if l, _, err := m.slots(); err != nil || !isName(l) {continue}
	out = append(out, m)}; return out }
```
[[CorpusOf]] [[IsName]] [[Model]] [[Slots]]
