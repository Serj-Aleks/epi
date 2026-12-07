```
// incog: нераспознанное слово w в словаре prtcl/incog.epi темы — «Слово : [ счётчик "первое предложение" ]»
func (q *Medium) incog(w, sentence string) error {
path := filepath.Join(q.themaDir(), "prtcl", "incog.epi")
n, s := 0, sentence
if v, ok := epiParam(path, format.Capital(w)); ok && len(v) == 1 && len(v[0].Items) == 2 {n, _ = strconv.Atoi(v[0].Items[0].Text); s = v[0].Items[1].Text}
return writeEpiParam(path, format.Capital(w), []format.Value{{Kind: format.Array, Items: []format.Value{{Kind: format.Integer, Text: strconv.Itoa(n + 1)}, {Kind: format.String, Text: s}}}}) }
```
[[Capital]] [[EpiParam]] [[Kind]] [[Medium]] [[ThemaDir]] [[Value]] [[WriteEpiParam]]
