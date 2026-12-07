// epi/script/infra/cncpt.go
package main
import ("fmt"; "log"; "os"; "path/filepath"; "sort"; "strconv"; "strings"; "time"; "unicode"; "unicode/utf8"; "epi/script/arca"; "epi/script/disp"; "epi/script/format")
// файлы концептов — фреймы .uic, модели «l-<g> …» / «r-<g> …» (dmodl.go); путь — из букв имени: <корень>/<буквы>/<имя>.uic
//
//	концепт автора  thema/<Тема>/X/x.uic
//	корень          lexic/radix/X/x.uic
//	системный фрейм sdict/X/x.uic
//	словари лексикона — поток предикаций .epi: lexic/preposit/P/L/U/S/plus.epi — plus : +
// letterPath: <корень>/<путь из букв имени — системный фрейм Sdir>/<имя>.uic; Sdir не ответил — пусто (в журнал)
func (q *Medium) letterPath(root, name string) string {
v, err := q.core.Invoke("Sdir", []format.Value{{Kind: format.String, Text: name}}, q.cenv)
if err != nil || v.Kind != format.String {log.Printf("Sdir %q: %v", name, err); return ""}; return filepath.Join(root, filepath.FromSlash(v.Text), strings.ToLower(name)+".uic") }
// epiPath: файл потока предикаций по буквам имени — <корень>/<буквы>/<имя>.epi (словари лексикона)
func (q *Medium) epiPath(root, name string) string {
p := q.letterPath(root, name)
if p == "" {return ""}; return strings.TrimSuffix(p, ".uic") + ".epi" }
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
if format.SameTerm(param, gidName) {q.reload = append(q.reload, frame); return fmt.Errorf("Gid выдаёт система при рождении концепта; он не меняется")}
if side, g, ok := disp.ModelSlot(param); ok {return q.writeSlot(frame, side, g, pred)}
if root, ok := q.linkRoot(param); ok {return q.writeLink(frame, param, pred, root, false)}
if format.SameTerm(param, "Rank") {return q.writeRank(frame, pred)}
if format.SameTerm(param, "Locus") {return q.writeLocus(frame, pred)}
path := q.conceptPath(frame)
if path == "" || q.inSdict(path) {path = q.conceptFile(frame)}
if !format.SameTerm(param, "Alias") {q.known(path); return q.writeParam(path, param, pred)}
old := readLink(path, "Alias")
if err := q.writeParam(path, "Alias", pred); err != nil {return err}
q.known(path); return q.syncAlias(frame, old, names(pred)) }
// writeRank: ранг концепта; пустой ранг (Rank :) — концепт больше не таксон, он убирается из Taxon всех дочерних
func (q *Medium) writeRank(frame string, pred []format.Value) error {
path := q.conceptFile(frame); q.known(path)
was := setting(path, "Rank") != ""
if err := q.writeParam(path, "Rank", pred); err != nil || !was || setting(path, "Rank") != "" {return err}
kids := q.invOf("Taxon", frame)
root, _ := q.linkRoot("Taxon")
for _, k := range kids {
	kp := q.conceptPath(k); if kp == "" {continue}
	d := readLink(kp, "Taxon")
	var ns []format.Value
	for _, n := range d {if !format.SameTerm(n, frame) {ns = append(ns, format.Value{Kind: format.Term, Text: n})}}
	if err := q.writeLink(conceptName(kp, ""), "Taxon", ns, root, false); err != nil {return err}}; return nil }
// writeParam: параметр концепта path — модель «Параметр : предикация» (пустое значение — «Параметр :»); есть — меняется на месте с прежним индексом, нет — новая в конце; повтор параметра убирается
func (q *Medium) writeParam(path, param string, pred []format.Value) error {
var lines []string
if b, err := arca.Read(path); err == nil {if lines, err = conceptLines(b); err != nil {return fmt.Errorf("%s: %w", path, err)}} else if !os.IsNotExist(err) {return err}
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
// withParams: параметры ps в модели ms — модель того же имени заменяется на месте (индекс прежний), новая — в конце
func withParams(ms, ps []disp.Model) []disp.Model {
for _, p := range ps {
	found := false
	for i := range ms {if format.SameTerm(ms[i].L, p.L) {ms[i].R, found = p.R, true; break}}
	if !found {ms = append(ms, p)}}; return ms }
// exOf: значение Ex фрейма (модели ms); нет — пусто
func exOf(ms []disp.Model) string {
for _, m := range ms {if format.SameTerm(m.L, "Ex") {return m.R}}; return "" }
// strList: список строк значением
func strList(ss []string) format.Value {
v := format.Value{Kind: format.Array, Items: []format.Value{}}
for _, s := range ss {v.Items = append(v.Items, format.Value{Kind: format.String, Text: s})}; return v }
// bodyLines: тело концепта path предикациями для интерпретатора — модели по Corpus (BodyPreds); тела нет — пусто
func bodyLines(path string, frame string) ([]string, error) {
ms, _, err := readModelsAt(path)
if err != nil {return nil, err}; return disp.BodyPreds(frame, ms) }
// loadConcepts: системные фреймы (sdict), концепты системной темы (ACTUS) и концепты текущей темы в контекст;
// концепт темы дополняет и переопределяет системный; вопросов при загрузке нет
func (q *Medium) loadConcepts() error {
on, of, ak := q.in.OnParam, q.in.OnFrame, q.in.Ask
q.in.OnParam, q.in.OnFrame, q.in.Ask = nil, nil, nil
defer func() {q.in.OnParam, q.in.OnFrame, q.in.Ask = on, of, ak}()
if err := q.loadConceptsIn(q.in, q.env, filepath.Join(q.dir, "sdict")); err != nil {return err}
if t, ok := q.themeExists(sysTheme); ok && !format.SameTerm(t, q.theme) {if err := q.loadConceptsIn(q.in, q.env, filepath.Join(q.themaRoot(), t)); err != nil {return err}}; return q.loadConceptsIn(q.in, q.env, q.themaDir()) }
// loadConceptsIn: концепты в папке root в контекст env интерпретатора in — имя из пути; у связи в контекст — только прямой список; тело — модели по Corpus (LoadFrame)
func (q *Medium) loadConceptsIn(in *disp.Interp, env *disp.Env, root string) error {return arca.Walk(root, func(path string, d os.DirEntry, err error) error {
	if os.IsNotExist(err) && path == root {return nil}
	if err != nil {return err}
	if d.IsDir() && d.Name() == "prtcl" {return filepath.SkipDir}
	if d.IsDir() || !strings.HasSuffix(path, ".uic") {return nil}
	b, err := arca.Read(path)
	if err != nil {return err}
	name := conceptName(path, root)
	ms, _, err := disp.ReadModels(b)
	if err != nil {return fmt.Errorf("%s: %w", path, err)}
	link := func(k string) bool {_, ok := q.linkRoot(k); return ok}
	if err := in.LoadFrame(env, name, ms, link); err != nil {return fmt.Errorf("%s: %w", path, err)}; return nil}) }
// conceptName: имя концепта из имени файла с прописной первой буквой (К/В/А/Д/Р/А/Т/квадрат.uic → Квадрат)
func conceptName(path, root string) string { return capital(strings.TrimSuffix(filepath.Base(path), ".uic")) }
// known: файл концепта темы в указатель (новый концепт виден сразу; кто ссылался на него раньше — уже в обратных, invIndex), файлы лексикона — нет
func (q *Medium) known(path string) {
if q.theme == "" || !strings.HasPrefix(path, q.themaDir()+string(filepath.Separator)) {return}
q.cidx[strings.ToLower(strings.TrimSuffix(filepath.Base(path), ".uic"))] = path
if setting(path, gidName) == "" {if err := q.gidNew(path); err != nil {log.Print(err)}} }
// gidNew: концепту path — следующий Gid (рождение; clone — новый концепт, номер исходного заменяется); концепт темы — в reload: номер виден и в контексте
func (q *Medium) gidNew(path string) error {
g, err := q.gauss(q.gidMax+1, gidWidth)
if err != nil {return fmt.Errorf("Gid: %w", err)}
if err := q.gidPut(path, g); err != nil {return err}
q.gidMax++
if q.theme != "" && strings.HasPrefix(path, q.themaDir()+string(filepath.Separator)) {q.reload = append(q.reload, conceptName(path, ""))}; return nil }
// gidPut: Gid g — моделью в конец файла концепта path (следующий свободный индекс); остальные модели и их запись не меняются; clone — прежний Gid меняется на месте (writeParam)
func (q *Medium) gidPut(path, g string) error {
ms, _, err := readModelsAt(path)
if err != nil {return err}
for _, m := range ms {if format.SameTerm(m.L, gidName) {return q.writeParam(path, gidName, []format.Value{{Kind: format.String, Text: g}})}}
nm := []disp.Model{{L: gidName, R: strconv.Quote(g)}}
all := append(ms, nm...)
if err := q.indexModels(all); err != nil {return err}
b, _ := arca.Read(path)
if len(b) > 0 && b[len(b)-1] != '\n' {b = append(b, '\n')}
m := all[len(all)-1]
return arca.Write(path, append(b, "l-"+m.G+" "+m.L+"\nr-"+m.G+" "+m.R+"\n"...)) }
// gidInit: при запуске — наибольший Gid по всем темам и их истории; концепт без Gid (давний, пришедший апдейтом или архивом) получает номер из истории своей темы (gidHist),
// если номер не занят другим концептом темы; нет — следующий, по порядку рождения — самый старый файл концепта
func (q *Medium) gidInit() error {
q.gidMax = -1
type born struct {path, theme string; t time.Time}
var none []born
used := map[string]bool{}
theme := func(p string) string {r, _ := filepath.Rel(q.themaRoot(), p); return strings.SplitN(filepath.ToSlash(r), "/", 2)[0]}
err := arca.Walk(q.themaRoot(), func(path string, d os.DirEntry, err error) error {
	if err != nil {return nil}
	if d.IsDir() && d.Name() == "prtcl" {return filepath.SkipDir}
	if d.IsDir() || !strings.HasSuffix(path, ".uic") {return nil}
	g := setting(path, gidName)
	if g == "" {
		b := born{path, theme(path), time.Now()}
		for _, f := range conceptFiles(path, path) {if st, err := arca.Info(f[0]); err == nil && st.ModTime().Before(b.t) {b.t = st.ModTime()}}
		none = append(none, b); return nil}
	n, err := q.gidNum(g)
	if err != nil {return fmt.Errorf("%s: Gid %s: %w", path, g, err)}
	used[theme(path)+"/"+g] = true
	if n > q.gidMax {q.gidMax = n}; return nil})
if err != nil {return err}
hist := map[string]map[string]string{}
ts, _ := q.themes()
for _, t := range ts {if hist[t], err = q.gidHist(t); err != nil {return err}}
sort.SliceStable(none, func(i, j int) bool {if !none[i].t.Equal(none[j].t) {return none[i].t.Before(none[j].t)}; return none[i].path < none[j].path})
back := 0
for _, b := range none {
	if g := hist[b.theme][strings.ToLower(conceptName(b.path, ""))]; g != "" && !used[b.theme+"/"+g] {
		if err := q.gidPut(b.path, g); err != nil {return err}
		used[b.theme+"/"+g] = true; back++; continue}
	if err := q.gidNew(b.path); err != nil {return err}}
if len(none) > 0 {log.Printf("Gid: из истории %d, выдано %d, наибольший — %d", back, len(none)-back, q.gidMax)}; return nil }
// gidNum: номер гаусс-индекса g — Gid, номер версии (Gindx)
func (q *Medium) gidNum(g string) (int, error) {
v, err := q.core.Invoke("Gindx", []format.Value{{Kind: format.Literal, Text: "@none"}, {Kind: format.String, Text: g}}, q.cenv)
if err != nil {return 0, err}
if v.Kind != format.Integer {return 0, fmt.Errorf("не гаусс-индекс")}
return strconv.Atoi(v.Text) }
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
if arca.Exists(dst) {return fmt.Errorf("Locus: в %s уже есть %s", loc, filepath.Base(src))}
old := filepath.Dir(src)
files := conceptFiles(src, dst)
for _, t := range []string{"md", "html"} {if b, err := arca.Read(strings.TrimSuffix(src, ".uic") + "." + t); err == nil {for _, m := range reImg.FindAllStringSubmatch(string(b), -1) {f := m[1] + m[2]; if f == filepath.Base(f) && arca.Exists(filepath.Join(old, "img", f)) {files = append(files, [2]string{filepath.Join(old, "img", f), filepath.Join(dir, "img", f)})}}}}
alone := true
if es, err := arca.Catalog(old); err == nil {for _, e := range es {if strings.HasSuffix(e.Name(), ".uic") && e.Name() != filepath.Base(src) {alone = false}}}
for i, f := range files {
	if arca.Exists(f[1]) {continue}
	if err := arca.MkDir(filepath.Dir(f[1])); err != nil {return err}
	if i > 0 && !alone && strings.Contains(f[0], string(filepath.Separator)+"img"+string(filepath.Separator)) && !strings.HasPrefix(filepath.Base(f[0]), strings.TrimSuffix(filepath.Base(src), ".uic")+".") {if err := arca.CopyFile(f[0], f[1]); err != nil {return err}; continue}
	if err := arca.Move(f[0], f[1]); err != nil {return err}}
for d := filepath.Join(old, "img"); ; d = filepath.Dir(d) {if d == q.themaDir() || arca.Remove(d) != nil && d != filepath.Join(old, "img") {break}}
q.cidx[strings.ToLower(strings.TrimSuffix(filepath.Base(dst), ".uic"))] = dst; return nil }
// setting: значение настройки концепта (Nord : Links) без кавычек
func setting(path, key string) string {
b, err := arca.Read(path)
if err != nil {return ""}
lines, _ := conceptLines(b)
for _, l := range lines {
	if !disp.IsParam(l) || !format.SameTerm(disp.LineKey(l), key) {continue}
	vs, err := format.Parse(strings.TrimSpace(l[strings.Index(l, ":")+1:]))
	if err == nil && len(vs) == 1 {return vs[0].Text}}; return "" }
// conceptPath: файл существующего концепта в теме, в лексиконе (radix) или системный фрейм (sdict); "" — концепта нет
func (q *Medium) conceptPath(name string) string {
if p := q.conceptFile(name); arca.Exists(p) {return p}
if p := q.letterPath(filepath.Join(q.dir, "lexic", "radix"), name); arca.Exists(p) {return p}; return q.sdictFile(name) }
// pathOf: файл концепта — системного фрейма (sys: только sdict) или по conceptPath (тема, лексикон корней, sdict)
func (q *Medium) pathOf(name string, sys bool) string {
if sys {return q.sdictFile(name)}; return q.conceptPath(name) }
// iconFile: картинка концепта — <папка>/<имя>.svg или <папка>/img/<имя>.png|jpg|jpeg|webp|gif|ico; системный фрейм (sys или концепт найден только в sdict) — своя svg или общая sdict/sdict.svg
func (q *Medium) iconFile(name string, sys bool) string {
if name == "" || strings.ContainsAny(name, "/\\") {return ""}
roots := []string{q.themaDir()}
if p := q.pathOf(name, sys); q.inSdict(p) {if s := strings.TrimSuffix(p, ".uic") + ".svg"; arca.Exists(s) {return s}; if s := filepath.Join(q.dir, "sdict", "sdict.svg"); arca.Exists(s) {return s}}
for _, c := range []string{"radix", "preposit"} {roots = append(roots, filepath.Join(q.dir, "lexic", c))}
base := strings.ToLower(name)
for _, r := range roots {
	dir := filepath.Dir(q.letterPath(r, name))
	if r == q.themaDir() {dir = filepath.Dir(q.conceptFile(name))}
	if p := filepath.Join(dir, base+".svg"); arca.Exists(p) {return p}
	for _, ext := range []string{"png", "jpg", "jpeg", "webp", "gif", "ico"} {if p := filepath.Join(dir, "img", base+"."+ext); arca.Exists(p) {return p}}}; return "" }
// settingList: имена в настройке-блоке концепта (Graph : [ nr ], List : [ Taxon ]); одно значение строкой — тоже (Graph : "nr")
func settingList(path, key string) []string {
b, err := arca.Read(path)
if err != nil {return nil}
lines, _ := conceptLines(b)
for _, l := range lines {
	if !disp.IsParam(l) || !format.SameTerm(disp.LineKey(l), key) {continue}
	vs, err := format.Parse(strings.TrimSpace(l[strings.Index(l, ":")+1:]))
	if err != nil {continue}
	if len(vs) == 1 && vs[0].Kind == format.String {return []string{vs[0].Text}}
	return names(vs)}; return nil }
// capital: имя объекта с прописной
func capital(w string) string {r, n := utf8.DecodeRuneInString(w); return string(unicode.ToUpper(r)) + w[n:] }
