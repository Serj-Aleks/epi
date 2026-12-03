// epi/script/infra/cncpt.go
package main
import ("encoding/json"; "fmt"; "log"; "os"; "path/filepath"; "sort"; "strings"; "unicode"; "unicode/utf8"; "epi/script/disp"; "epi/script/format")
// файлы концептов: модель — одна строка, ключей и индексов нет; путь — из букв имени: <тема>/<буквы>/<имя>.uic
//
//	интерпретатор  lexic/preposit/A/R/I/F/M/arifm.uic
//	               Preposit : [ * + - / ]
//	алиас          lexic/preposit/P/L/U/S/plus.uic
//	               plus : +
//	концепт автора thema/<Тема>/X/x.uic
//	               A : 5
// letterPath: <корень>/<путь из букв имени — системный фрейм Sdir>/<имя>.uic; Sdir не ответил — пусто (в журнал)
func (q *Medium) letterPath(root, name string) string {
v, err := q.core.Invoke("Sdir", []format.Value{{Kind: format.String, Text: name}}, q.cenv)
if err != nil || v.Kind != format.String {log.Printf("Sdir %q: %v", name, err); return ""}; return filepath.Join(root, filepath.FromSlash(v.Text), strings.ToLower(name)+".uic") }
// writeLines: файл целиком через временный файл
func writeLines(path string, lines []string) error {
if err := os.MkdirAll(filepath.Dir(path), 0755); err != nil {return err}
tmp := path + ".tmp"
if err := os.WriteFile(tmp, []byte(strings.Join(lines, "\n")+"\n"), 0644); err != nil {return err}; return os.Rename(tmp, path) }
// conceptFile: файл концепта темы — по указателю (клон лежит по пути другого концепта), иначе по буквам имени
func (q *Medium) conceptFile(name string) string {
if p, ok := q.cidx[strings.ToLower(name)]; ok {return p}; return q.letterPath(q.themaDir(), name) }
// conceptLines: параметры концепта строками «Параметр : значение» (модели вне тела, dmodl.go) и строки тела прежней записи
func conceptLines(b []byte) ([]string, error) {
ms, legacy, err := disp.ReadModels(b)
if err != nil {return nil, err}; return append(disp.ParamLines(ms), legacy...), nil }
// writeConcept: «Фрейм.l-OOT : …» / «Фрейм.r-OOT : …» — слот модели (writeSlot); иначе параметр фрейма автора строкой в файле концепта (темы или корня lexic/radix) — у системного фрейма (sdict) в концепт темы, повторное определение заменяет строку; синонимы — группа
func (q *Medium) writeConcept(frame, param string, pred []format.Value) error {
if q.theme == "" {return nil}
if side, g, ok := disp.ModelSlot(param); ok {return q.writeSlot(frame, side, g, pred)}
if root, ok := q.linkRoot(param); ok {return q.writeLink(frame, param, pred, root, false)}
if format.SameTerm(param, "Rank") {return q.writeRank(frame, pred)}
if format.SameTerm(param, "Locus") {return q.writeLocus(frame, pred)}
path := q.conceptPath(frame)
if path == "" || q.inSdict(path) {path = q.conceptFile(frame)}
if !format.SameTerm(param, "Alias") {q.known(path); return q.writeParam(path, param, pred)}
old, _ := readLink(path, "Alias")
if err := q.writeParam(path, "Alias", pred); err != nil {return err}
q.known(path); return q.syncAlias(frame, old, names(pred)) }
// writeRank: ранг концепта; пустой ранг (Rank :) — концепт больше не таксон, он убирается из Taxon всех дочерних
func (q *Medium) writeRank(frame string, pred []format.Value) error {
path := q.conceptFile(frame); q.known(path)
was := setting(path, "Rank") != ""
if err := q.writeParam(path, "Rank", pred); err != nil || !was || setting(path, "Rank") != "" {return err}
_, kids := readLink(path, "Taxon")
root, _ := q.linkRoot("Taxon")
for _, k := range kids {
	kp := q.conceptPath(k); if kp == "" {continue}
	d, _ := readLink(kp, "Taxon")
	var ns []format.Value
	for _, n := range d {if !format.SameTerm(n, frame) {ns = append(ns, format.Value{Kind: format.Term, Text: n})}}
	if err := q.writeLink(conceptName(kp, ""), "Taxon", ns, root, false); err != nil {return err}}; return nil }
// writeParam: параметр концепта path — модель «Параметр : предикация» (пустое значение — «Параметр :»); есть — меняется на месте с прежним индексом, нет — новая в конце; повтор параметра убирается
func (q *Medium) writeParam(path, param string, pred []format.Value) error {
var lines []string
if b, err := os.ReadFile(path); err == nil {if lines, err = conceptLines(b); err != nil {return fmt.Errorf("%s: %w", path, err)}} else if !os.IsNotExist(err) {return err}
text := strings.TrimRight(param + " : " + strings.ReplaceAll(format.Canon(pred), "\n", " . "), " ")
found := false
out := lines[:0]
for _, l := range lines {if disp.IsParam(l) && format.SameTerm(disp.LineKey(l), param) {if found {continue}; l, found = text, true}; out = append(out, l)}
if !found {out = append(out, text)}; return q.writeParamLines(path, out) }
// writeBody: тело фрейма «Фрейм : [ … ]» — моделями в файле концепта (toModels) и модель Corpus со списком их индексов; прежнее тело (модели по Corpus) убирается
func (q *Medium) writeBody(frame string, body []format.Value) error {
if q.theme == "" {return nil}
preds, err := disp.Split(format.Canon(body))
if err != nil {return err}
path := q.conceptFile(frame)
if err := q.setBody(path, frame, preds); err != nil {return err}; q.known(path); return nil }
// setBody: тело концепта path — предикации preds моделями (ToModels; живые формулы — параметрами), модель Corpus — их индексы; прежние модели тела и тело прежней записи (строки, Corpus в json) убираются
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
if err := q.writeModels(path, out, nil); err != nil {return err}
if _, ok := readCorpus(path); !ok {return nil}
if err := q.writeCorpus(path, nil); err != nil {return err}
// json, где было только тело, после переноса пуст — убирается (убрать вместе с readCorpus)
jp := strings.TrimSuffix(path, ".uic") + ".json"
if b, err := os.ReadFile(jp); err == nil && strings.TrimSpace(string(b)) == "{}" {return os.Remove(jp)}; return nil }
// withParams: параметры ps в модели ms — модель того же имени заменяется на месте (индекс прежний), новая — в конце
func withParams(ms, ps []disp.Model) []disp.Model {
for _, p := range ps {
	found := false
	for i := range ms {if format.SameTerm(ms[i].L, p.L) {ms[i].R, found = p.R, true; break}}
	if !found {ms = append(ms, p)}}; return ms }
// exOf: значение Ex фрейма (модели ms); нет — пусто
func exOf(ms []disp.Model) string {
for _, m := range ms {if format.SameTerm(m.L, "Ex") {return m.R}}; return "" }
// readCorpus: тело прежней записи — json концепта path (ключ Corpus); ok — ключ есть (переносится в модели при загрузке — loadConceptsIn; убрать, когда темы переведены)
func readCorpus(path string) ([]string, bool) {
b, err := os.ReadFile(strings.TrimSuffix(path, ".uic") + ".json")
if err != nil {return nil, false}
var m map[string]any
if json.Unmarshal(b, &m) != nil {return nil, false}
l, ok := m[disp.CorpusKey].([]any)
if !ok {return nil, false}
var out []string
for _, x := range l {if s, ok := x.(string); ok {out = append(out, s)}}; return out, true }
// writeCorpus: тело в json концепта path ключом Corpus — системный фрейм Scrib (с Leg, Phon); пустое тело убирает ключ, json без ключей не заводится
func (q *Medium) writeCorpus(path string, preds []string) error {
_, err := q.core.Invoke("Scrib", []format.Value{{Kind: format.String, Text: q.satJson(path)}, strList(preds)}, q.cenv); return err }
// strList: список строк значением
func strList(ss []string) format.Value {
v := format.Value{Kind: format.Array, Items: []format.Value{}}
for _, s := range ss {v.Items = append(v.Items, format.Value{Kind: format.String, Text: s})}; return v }
// bodyLines: тело концепта path предикациями для интерпретатора — модели по Corpus (bodyPreds), иначе прежняя запись (Corpus в json, строки после параметров)
func bodyLines(path string, frame string) ([]string, error) {
ms, legacy, err := readModelsAt(path)
if err != nil {return nil, err}
if _, cm := disp.CorpusOf(ms); cm != nil {return disp.BodyPreds(frame, ms)}
old, ok := readCorpus(path)
if !ok {old = legacy}
if len(old) == 0 {return nil, nil}
bm, live, err := disp.ToModels(frame, exOf(ms), old)
if err != nil {return nil, err}
ms = withParams(ms, live)
var gs []string
for i := range bm {bm[i].G = fmt.Sprintf("~%d", i); gs = append(gs, bm[i].G)}
return disp.BodyPreds(frame, append(append(ms, bm...), disp.Model{L: disp.CorpusKey, R: strings.Join(gs, " ")})) }
// loadConcepts: системные фреймы (sdict), концепты системной темы (ACTUS) и концепты текущей темы в контекст;
// концепт темы дополняет и переопределяет системный; вопросов при загрузке нет
func (q *Medium) loadConcepts() error {
on, of, ak := q.in.OnParam, q.in.OnFrame, q.in.Ask
q.in.OnParam, q.in.OnFrame, q.in.Ask = nil, nil, nil
defer func() {q.in.OnParam, q.in.OnFrame, q.in.Ask = on, of, ak}()
if err := q.loadConceptsIn(q.in, q.env, filepath.Join(q.dir, "sdict")); err != nil {return err}
if t, ok := q.themeExists(sysTheme); ok && !format.SameTerm(t, q.theme) {if err := q.loadConceptsIn(q.in, q.env, filepath.Join(q.themaRoot(), t)); err != nil {return err}}; return q.loadConceptsIn(q.in, q.env, q.themaDir()) }
// loadConceptsIn: концепты в папке root в контекст env интерпретатора in — имя из пути; у связи в контекст — только прямой список; тело — модели по Corpus (bodyLines);
// тело прежней записи (Corpus в json, строки файла) в теме один раз переносится в модели, строки «Имя : значение» получают индексы (убрать, когда темы переведены)
func (q *Medium) loadConceptsIn(in *disp.Interp, env *disp.Env, root string) error {return filepath.WalkDir(root, func(path string, d os.DirEntry, err error) error {
	if os.IsNotExist(err) && path == root {return nil}
	if err != nil {return err}
	if d.IsDir() && d.Name() == "prtcl" {return filepath.SkipDir}
	if d.IsDir() || !strings.HasSuffix(path, ".uic") {return nil}
	b, err := os.ReadFile(path)
	if err != nil {return err}
	name := conceptName(path, root)
	ms, legacy, err := disp.ReadModels(b)
	if err != nil {return fmt.Errorf("%s: %w", path, err)}
	if _, cm := disp.CorpusOf(ms); cm == nil && !q.inSdict(path) && q.theme != "" {
		old, ok := readCorpus(path)
		if !ok {old = legacy}
		if len(old) > 0 {
			if err := q.setBody(path, name, old); err != nil {return fmt.Errorf("%s: %w", path, err)}
			if ms, _, err = readModelsAt(path); err != nil {return err}}}
	if !q.inSdict(path) && q.theme != "" && unindexed(ms) {
		if err := q.writeModels(path, ms, legacy); err != nil {return fmt.Errorf("%s: %w", path, err)}}
	link := func(k string) bool {_, ok := q.linkRoot(k); return ok}
	if err := in.LoadFrame(env, name, ms, link); err != nil {return fmt.Errorf("%s: %w", path, err)}; return nil}) }
// indexLexic: файлы лексикона (lexic: корни radix, алиасы preposit) — строки «Имя : значение» получают индексы, как концепты тем при открытии (убрать, когда переведены)
func (q *Medium) indexLexic() error {return filepath.WalkDir(filepath.Join(q.dir, "lexic"), func(path string, d os.DirEntry, err error) error {
	if os.IsNotExist(err) {return nil}
	if err != nil || d.IsDir() || !strings.HasSuffix(path, ".uic") {return err}
	ms, legacy, err := readModelsAt(path)
	if err != nil || !unindexed(ms) {return err}; return q.writeModels(path, ms, legacy)}) }
// unindexed: есть модель без индекса — файл прежней записи (убрать вместе с переносом в loadConceptsIn)
func unindexed(ms []disp.Model) bool {
for _, m := range ms {if m.G == "" {return true}}; return false }
// conceptName: имя концепта из имени файла с прописной первой буквой (К/В/А/Д/Р/А/Т/квадрат.uic → Квадрат)
func conceptName(path, root string) string { return capital(strings.TrimSuffix(filepath.Base(path), ".uic")) }
// known: файл концепта темы в указатель (новый концепт виден сразу, ссылки на него из контента — в его обратный Links), файлы лексикона — нет
func (q *Medium) known(path string) {
if q.theme == "" || !strings.HasPrefix(path, q.themaDir()+string(filepath.Separator)) {return}
k := strings.ToLower(strings.TrimSuffix(filepath.Base(path), ".uic"))
_, was := q.cidx[k]; q.cidx[k] = path
if !was {q.backRefs(path)} }
// backRefs: новый концепт получает в обратный список Links тех, кто уже ссылался на него в контенте ([[Имя]] до его появления)
func (q *Medium) backRefs(path string) {
name := conceptName(path, ""); var add []string
for _, p := range q.cidx {if p == path {continue}; d, _ := readLink(p, "Links"); for _, n := range d {if strings.EqualFold(n, name) {add = append(add, conceptName(p, ""))}}}
if len(add) == 0 {return}
d, i := readLink(path, "Links")
for _, n := range add {if !has(i, n) {i = append(i, n)}}
sort.Strings(i); q.writeLists(path, "Links", d, i) }
// locus: место концепта темы — папка его файла от папки темы (N/U/M); у концепта лексикона — пусто
func (q *Medium) locus(p string) string {
rel, err := filepath.Rel(q.themaDir(), filepath.Dir(p))
if q.theme == "" || err != nil || strings.HasPrefix(rel, "..") {return ""}; return filepath.ToSlash(rel) }
// writeLocus: Концепт.Locus : путь — концепт со спутниками, img/<имя>.* и картинками контента переезжает в папку темы
// путь — внутри темы, не в prtcl и img, файла с тем же именем там нет; Locus в файл не пишется, связи по имени не меняются
// картинки контента: остались ли в старой папке другие концепты — копируются, нет — переезжают; пустые папки убираются
func (q *Medium) writeLocus(frame string, pred []format.Value) error {
src := q.conceptPath(frame)
if src == "" || q.locus(src) == "" {return fmt.Errorf("Locus: нет концепта темы %s", frame)}
loc := strings.Trim(strings.ReplaceAll(strings.Trim(format.Canon(pred), `" `), " ", ""), "/")
parts := strings.Split(loc, "/")
for _, s := range parts {if s == "" || s == "." || s == ".." || strings.EqualFold(s, "prtcl") || strings.EqualFold(s, "img") {return fmt.Errorf("Locus: путь %q не годится — внутри темы, без prtcl, img и ..", loc)}}
dir := filepath.Join(append([]string{q.themaDir()}, parts...)...)
dst := filepath.Join(dir, filepath.Base(src))
if dst == src {return nil}
if exists(dst) {return fmt.Errorf("Locus: в %s уже есть %s", loc, filepath.Base(src))}
old := filepath.Dir(src)
files := conceptFiles(src, dst)
for _, t := range []string{"md", "html"} {if b, err := os.ReadFile(strings.TrimSuffix(src, ".uic") + "." + t); err == nil {for _, m := range reImg.FindAllStringSubmatch(string(b), -1) {f := m[1] + m[2]; if f == filepath.Base(f) && exists(filepath.Join(old, "img", f)) {files = append(files, [2]string{filepath.Join(old, "img", f), filepath.Join(dir, "img", f)})}}}}
alone := true
if es, err := os.ReadDir(old); err == nil {for _, e := range es {if strings.HasSuffix(e.Name(), ".uic") && e.Name() != filepath.Base(src) {alone = false}}}
for i, f := range files {
	if exists(f[1]) {continue}
	if err := os.MkdirAll(filepath.Dir(f[1]), 0755); err != nil {return err}
	if i > 0 && !alone && strings.Contains(f[0], string(filepath.Separator)+"img"+string(filepath.Separator)) && !strings.HasPrefix(filepath.Base(f[0]), strings.TrimSuffix(filepath.Base(src), ".uic")+".") {if err := copyFile(f[0], f[1]); err != nil {return err}; continue}
	if err := os.Rename(f[0], f[1]); err != nil {return err}}
for d := filepath.Join(old, "img"); ; d = filepath.Dir(d) {if d == q.themaDir() || os.Remove(d) != nil && d != filepath.Join(old, "img") {break}}
q.cidx[strings.ToLower(strings.TrimSuffix(filepath.Base(dst), ".uic"))] = dst; return nil }
// setting: значение настройки концепта (Nord : Links) без кавычек
func setting(path, key string) string {
b, err := os.ReadFile(path)
if err != nil {return ""}
lines, _ := conceptLines(b)
for _, l := range lines {
	if !disp.IsParam(l) || !format.SameTerm(disp.LineKey(l), key) {continue}
	vs, err := format.Parse(strings.TrimSpace(l[strings.Index(l, ":")+1:]))
	if err == nil && len(vs) == 1 {return vs[0].Text}}; return "" }
// conceptPath: файл существующего концепта в теме, в лексиконе (radix) или системный фрейм (sdict); "" — концепта нет
func (q *Medium) conceptPath(name string) string {
if p := q.conceptFile(name); exists(p) {return p}
if p := q.letterPath(filepath.Join(q.dir, "lexic", "radix"), name); exists(p) {return p}; return q.sdictFile(name) }
// pathOf: файл концепта — системного фрейма (sys: только sdict) или по conceptPath (тема, лексикон корней, sdict)
func (q *Medium) pathOf(name string, sys bool) string {
if sys {return q.sdictFile(name)}; return q.conceptPath(name) }
// iconFile: картинка концепта — <папка>/<имя>.svg или <папка>/img/<имя>.png|jpg|jpeg|webp|gif|ico; системный фрейм (sys или концепт найден только в sdict) — своя svg или общая sdict/sdict.svg
func (q *Medium) iconFile(name string, sys bool) string {
if name == "" || strings.ContainsAny(name, "/\\") {return ""}
roots := []string{q.themaDir()}
if p := q.pathOf(name, sys); q.inSdict(p) {if s := strings.TrimSuffix(p, ".uic") + ".svg"; exists(s) {return s}; if s := filepath.Join(q.dir, "sdict", "sdict.svg"); exists(s) {return s}}
for _, c := range []string{"radix", "preposit"} {roots = append(roots, filepath.Join(q.dir, "lexic", c))}
base := strings.ToLower(name)
for _, r := range roots {
	dir := filepath.Dir(q.letterPath(r, name))
	if r == q.themaDir() {dir = filepath.Dir(q.conceptFile(name))}
	if p := filepath.Join(dir, base+".svg"); exists(p) {return p}
	for _, ext := range []string{"png", "jpg", "jpeg", "webp", "gif", "ico"} {if p := filepath.Join(dir, "img", base+"."+ext); exists(p) {return p}}}; return "" }
// settingList: имена в настройке-блоке концепта (Graph : [ nr ], List : [ Taxon ]); одно значение строкой — тоже (Graph : "nr")
func settingList(path, key string) []string {
b, err := os.ReadFile(path)
if err != nil {return nil}
lines, _ := conceptLines(b)
for _, l := range lines {
	if !disp.IsParam(l) || !format.SameTerm(disp.LineKey(l), key) {continue}
	vs, err := format.Parse(strings.TrimSpace(l[strings.Index(l, ":")+1:]))
	if err != nil {continue}
	if len(vs) == 1 && vs[0].Kind == format.String {return []string{vs[0].Text}}
	return names(vs)}; return nil }
// exists: файл есть
func exists(path string) bool {_, err := os.Stat(path); return err == nil }
// capital: имя объекта с прописной
func capital(w string) string {r, n := utf8.DecodeRuneInString(w); return string(unicode.ToUpper(r)) + w[n:] }
