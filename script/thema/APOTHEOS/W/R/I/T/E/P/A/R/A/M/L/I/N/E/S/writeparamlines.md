```
// writeParamLines: строки «Имя : значение» — параметры концепта path: модель параметра сохраняет индекс и место, новый — в конце со следующим индексом, параметр, которого в строках нет, убирается; тело не трогается
func (q *Medium) writeParamLines(path string, lines []string) error {
ms, legacy, err := readModelsAt(path)
if err != nil {return err}
var params []disp.Model
var keep []string
for _, l := range lines {
	if !disp.IsParam(l) {keep = append(keep, l); continue}
	params = append(params, disp.Model{L: disp.LineKey(l), R: disp.BareSlot(strings.TrimSpace(strings.TrimPrefix(l, disp.LineKey(l)+" :")))})}
if keep == nil {keep = legacy}
body, _ := disp.CorpusOf(ms)
used := make([]bool, len(params))
var out []disp.Model
for _, m := range ms {
	if _, ok := body[m.G]; format.SameTerm(m.L, disp.CorpusKey) || (ok && m.G != "") {out = append(out, m); continue}
	for j, p := range params {if !used[j] && format.SameTerm(p.L, m.L) {used[j], p.G = true, m.G; out = append(out, p); break}}}
for j, p := range params {if !used[j] {out = append(out, p)}}; return q.writeModels(path, out, keep) }
```
[[BareSlot]] [[CorpusKey]] [[CorpusOf]] [[IsParam]] [[LineKey]] [[Medium]] [[Model]] [[ReadModelsAt]] [[SameTerm]] [[WriteModels]]
