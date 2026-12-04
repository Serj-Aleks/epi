```
// CorpusOf: индексы тела (правый слот модели Corpus) и сама модель Corpus; тела нет — nil
func CorpusOf(ms []Model) (map[string]int, *Model) {
for i := range ms {
	if format.SameTerm(ms[i].L, CorpusKey) {
		at := map[string]int{}
		for j, g := range strings.Fields(strings.Trim(ms[i].R, "[ ]")) {at[g] = j}; return at, &ms[i]}}; return nil, nil }
```
[[CorpusKey]] [[Model]] [[SameTerm]]
