// epi/script/infra/model.go
// model: запись моделей в файл концепта (модели — disp/model.go): индексы новых моделей (Gindx), параметры строками «Имя : значение»
package main
import ("fmt"; "os"; "strings"; "epi/script/disp"; "epi/script/format")
// (q) indexModels: модели без индекса — следующие свободные после наибольшего (Gindx)
func (q *Medium) indexModels(ms []disp.Model) error {
next := 0
for _, m := range ms {
	if m.G == "" {continue}
	v, err := q.core.Invoke("Gindx", []format.Value{{Kind: format.Literal, Text: "@none"}, {Kind: format.String, Text: m.G}}, q.cenv)
	if err != nil {return err}
	if n, ok := intOf(v); ok && n+1 > next {next = n + 1}}
for i := range ms {
	if ms[i].G != "" {continue}
	v, err := q.core.Invoke("Gindx", []format.Value{{Kind: format.Integer, Text: fmt.Sprint(next)}}, q.cenv)
	if err != nil {return err}
	ms[i].G, next = v.Text, next+1}; return nil }
// intOf: целое значение
func intOf(v format.Value) (int, bool) {
var n int
if v.Kind != format.Integer {return 0, false}
_, err := fmt.Sscan(v.Text, &n); return n, err == nil }
// writeModels: модели в файл концепта path (индексы — indexModels)
func (q *Medium) writeModels(path string, ms []disp.Model, legacy []string) error {
if err := q.indexModels(ms); err != nil {return err}; return writeLines(path, disp.ModelsText(ms, legacy)) }
// readModelsAt: модели файла концепта path; нет файла — пусто
func readModelsAt(path string) ([]disp.Model, []string, error) {
b, err := os.ReadFile(path)
if os.IsNotExist(err) {return nil, nil, nil}
if err != nil {return nil, nil, err}
ms, legacy, err := disp.ReadModels(b)
if err != nil {return nil, nil, fmt.Errorf("%s: %w", path, err)}; return ms, legacy, nil }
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
