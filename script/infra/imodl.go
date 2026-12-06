// epi/script/infra/imodl.go
// imodl: запись моделей в файл концепта (модели — disp/dmodl.go): индексы новых моделей (Gindx), параметры строками «Имя : значение»
package main
import ("fmt"; "log"; "os"; "strings"; "epi/script/arca"; "epi/script/disp"; "epi/script/format")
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
if err := q.indexModels(ms); err != nil {return err}; return arca.WriteLines(path, disp.ModelsText(ms, legacy)) }
// readModelsAt: модели файла концепта path; нет файла — пусто
func readModelsAt(path string) ([]disp.Model, []string, error) {
b, err := arca.Read(path)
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
// writeSlot: слот side (l, r) модели g концепта темы frame — текстом предикации (в [ … ] — содержимое скобок: значение не вычисляется); новой модели — индекс g и место в конце Corpus;
// когда у моделей тела оба слота заполнены — фрейм перечитывается после предикации (reload)
func (q *Medium) writeSlot(frame, side, g string, pred []format.Value) error {
path := q.conceptPath(frame)
if path == "" || q.inSdict(path) {return fmt.Errorf("%s: нет концепта темы (системный фрейм sdict правится через репозиторий)", frame)}
ms, legacy, err := readModelsAt(path)
if err != nil {return err}
if len(pred) == 1 && pred[0].Kind == format.Array {pred = pred[0].Items}
text := strings.ReplaceAll(format.Canon(pred), "\n", " . ")
i := -1
for j := range ms {if ms[j].G == g {i = j}}
if i < 0 {
	_, cm := disp.CorpusOf(ms)
	if cm == nil {ms = append(ms, disp.Model{L: disp.CorpusKey, R: g})} else {cm.R = strings.TrimSpace(cm.R + " " + g)}
	ms = append(ms, disp.Model{G: g}); i = len(ms) - 1}
if side == "l" {ms[i].L = text} else {ms[i].R = text}
if err := q.writeModels(path, ms, legacy); err != nil {return err}
body, _ := disp.CorpusOf(ms)
for _, m := range ms {if _, ok := body[m.G]; ok && (m.L == "" || m.R == "") {return nil}}
q.reload = append(q.reload, frame); return nil }
// reloadFrames: фреймы reload — из файла в контекст темы заново (вопросов и записи нет); ошибка — в журнал
func (q *Medium) reloadFrames() {
on, of, ak := q.in.OnParam, q.in.OnFrame, q.in.Ask
q.in.OnParam, q.in.OnFrame, q.in.Ask = nil, nil, nil
defer func() {q.in.OnParam, q.in.OnFrame, q.in.Ask = on, of, ak}()
link := func(k string) bool {_, ok := q.linkRoot(k); return ok}
for _, f := range q.reload {
	ms, _, err := readModelsAt(q.conceptPath(f))
	if err == nil {err = q.in.LoadFrame(q.env, f, ms, link)}
	if err != nil {log.Printf("%s: %v", f, err)}}
q.reload = nil }
