```
// setBody: тело концепта path — предикации preds моделями (ToModels; живые формулы — параметрами), модель Corpus — их индексы; прежние модели тела убираются
func (q *Medium) setBody(path, frame string, preds []string) error {
ms, _, err := readModelsAt(path)
if err != nil {return err}
bm, live, err := disp.ToModels(frame, exOf(ms), preds)
if err != nil {return err}
body, _ := disp.CorpusOf(ms)
var out []disp.Model
for _, m := range ms {if _, ok := body[m.G]; !format.SameTerm(m.L, disp.CorpusKey) && !(ok && m.G != "") {out = append(out, m)}}
out = withParams(out, live)
if err := q.indexModels(out); err != nil {return err}
out = append(out, bm...)
if err := q.indexModels(out); err != nil {return err}
var gs []string
for _, m := range out[len(out)-len(bm):] {gs = append(gs, m.G)}
if len(gs) > 0 {out = append(out, disp.Model{L: disp.CorpusKey, R: strings.Join(gs, " ")})}
return q.writeModels(path, out, nil) }
```
[[CorpusKey]] [[CorpusOf]] [[ExOf]] [[IndexModels]] [[Medium]] [[Model]] [[ReadModelsAt]] [[SameTerm]] [[ToModels]] [[WithParams]] [[WriteModels]]
