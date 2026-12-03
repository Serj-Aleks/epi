// epi/script/infra/sdict.go
package main
import ("archive/tar"; "compress/gzip"; "fmt"; "io"; "net/http"; "os"; "path/filepath"; "sort"; "strconv"; "strings"; "unicode/utf8"; "epi/script/disp"; "epi/script/format")
// sdict: системные фреймы — папка sdict рядом с кодом (апдейт заменяет её целиком), на машине не меняется
// sdictFile: файл системного фрейма — sdict/<первая буква>/<имя>.uic; нет — пусто
func (q *Medium) sdictFile(name string) string {
r, n := utf8.DecodeRuneInString(name)
if n == 0 {return ""}
if p := filepath.Join(q.dir, "sdict", strings.ToUpper(string(r)), strings.ToLower(name)+".uic"); exists(p) {return p}; return "" }
// inSdict: файл лежит в системной папке sdict (не меняется в script)
func (q *Medium) inSdict(p string) bool { return p != "" && strings.HasPrefix(p, filepath.Join(q.dir, "sdict")+string(filepath.Separator)) }
// sdictName: имя по файлу sdict — интерпретатор со строчной, как пишется (arifm), фрейм — с прописной (Sdir)
func (q *Medium) sdictName(p string) string {
if f := q.in.FrameOf(strings.TrimSuffix(filepath.Base(p), ".uic")); f != nil && q.inSdict(p) {return f.Name}; return conceptName(p, "") }
// sdictList: системные фреймы и интерпретаторы (имя со строчной, как пишется) для карточки темы — имя, картинка, число параметров, спутники; в алфавите темы
func (q *Medium) sdictList() []map[string]string {
out := []map[string]string{}
filepath.WalkDir(filepath.Join(q.dir, "sdict"), func(p string, d os.DirEntry, err error) error {
	if err != nil || d.IsDir() || !strings.HasSuffix(p, ".uic") {return nil}
	name, np, sats := q.sdictName(p), 0, []string{}
	if b, err := os.ReadFile(p); err == nil {ls, _ := conceptLines(b); for _, l := range ls {if disp.IsParam(l) {np++}}}
	for _, t := range satTypes {if exists(strings.TrimSuffix(p, ".uic") + "." + t) {sats = append(sats, t)}}
	r := map[string]string{"name": name, "params": strconv.Itoa(np), "sats": strings.Join(sats, " ")}
	if q.iconFile(name, true) != "" {r["icon"] = "/api/icon?sys=1&name=" + name}
	out = append(out, r); return nil})
sort.Slice(out, func(i, j int) bool {return q.aLess(out[i]["name"], out[j]["name"])}); return out }
// sdictUpdate: sdict из репозитория — архив ветки, из него только script/sdict во временную папку; проверка: загрузка и Sdir;
// не прошла — sdict прежний, ошибка; прошла — папка заменяется целиком, контекст ядра и темы заново; ответ — число фреймов
func (q *Medium) sdictUpdate() (int, error) {
resp, err := http.Get(sdictSource)
if err != nil {return 0, fmt.Errorf("репозиторий недоступен: %v — проверьте сеть", err)}
defer resp.Body.Close()
if resp.StatusCode != http.StatusOK {return 0, fmt.Errorf("репозиторий ответил %s", resp.Status)}
gz, err := gzip.NewReader(resp.Body)
if err != nil {return 0, fmt.Errorf("архив не читается: %v", err)}
dir, tmp := filepath.Join(q.dir, "sdict"), filepath.Join(q.dir, "sdict.new")
os.RemoveAll(tmp)
defer os.RemoveAll(tmp)
tr, n := tar.NewReader(gz), 0
for {
	h, err := tr.Next()
	if err == io.EOF {break}
	if err != nil {return 0, fmt.Errorf("архив не читается: %v", err)}
	_, rel, _ := strings.Cut(h.Name, "/")
	rel, ok := strings.CutPrefix(rel, "script/sdict/")
	if !ok || h.Typeflag != tar.TypeReg || rel == "" || strings.Contains(rel, "..") {continue}
	dst := filepath.Join(tmp, filepath.FromSlash(rel))
	if err := os.MkdirAll(filepath.Dir(dst), 0755); err != nil {return 0, err}
	b, err := io.ReadAll(tr)
	if err != nil {return 0, err}
	if err := os.WriteFile(dst, b, 0644); err != nil {return 0, err}
	if strings.HasSuffix(rel, ".uic") {n++}}
if n == 0 {return 0, fmt.Errorf("в репозитории нет фреймов sdict — sdict не изменён")}
core, cenv := disp.New(coreLimit, nil), disp.NewEnv(nil)
core.Root = q.dir
if err := q.loadConceptsIn(core, cenv, tmp); err != nil {return 0, fmt.Errorf("новый sdict не загрузился: %v — sdict не изменён", err)}
if err := sdictCheck(core, cenv); err != nil {return 0, fmt.Errorf("в новом sdict не работает %v — sdict не изменён", err)}
old := filepath.Join(q.dir, "sdict.old")
os.RemoveAll(old)
if err := os.Rename(dir, old); err != nil && !os.IsNotExist(err) {return 0, err}
if err := os.Rename(tmp, dir); err != nil {os.Rename(old, dir); return 0, err}
os.RemoveAll(old)
q.core, q.cenv, q.env, q.lords = core, cenv, disp.NewEnv(nil), nil
if err := q.loadAliases(); err != nil {return n, err}
if q.theme != "" {if err := q.loadConcepts(); err != nil {return n, err}}; return n, nil }
// sdictCheck: системные фреймы, которые вызывает ядро, отвечают: Sdir (путь концепта), Verb и Concord (темы на графе), Nomin (Links), Lord (литеральный порядок), Seans (список сеансов), Lapsus (ошибки в сеансе), Versus (строка сеанса), Obscura (база нераспознанных), Lexis и Frasis (транслятор: слова, предложения), Prcdnt (ситуации процесса), Lemma (термины словарей), Dispos (порядок вкладок), Includ (трансклюзии), Synom (группа синонимов), Prob (допустимое имя), Typog (md в html), Novus (имя сеанса), Spectr (значения параметров совпадают с кодом: типы спутников, связи графа; в Plura — все связи); Scrib, Defin, Situs пишут файл — не вызываются
func sdictCheck(core *disp.Interp, cenv *disp.Env) error {
a := format.Value{Kind: format.String, Text: "A"}
l := format.Value{Kind: format.Array, Items: []format.Value{{Kind: format.Array, Items: []format.Value{a}}}}
if _, err := core.Invoke("Sdir", []format.Value{a}, cenv); err != nil {return fmt.Errorf("Sdir (путь концепта из букв имени): %v", err)}
if _, err := core.Invoke("Verb", []format.Value{a}, cenv); err != nil {return fmt.Errorf("Verb (слова имени): %v", err)}
if _, err := core.Invoke("Concord", []format.Value{l, l, {Kind: format.Integer, Text: "3"}}, cenv); err != nil {return fmt.Errorf("Concord (совпадение слов имён): %v", err)}
if _, err := core.Invoke("Nomin", []format.Value{{Kind: format.String, Text: "[[A]]"}}, cenv); err != nil {return fmt.Errorf("Nomin (ссылки [[ ]] для Links): %v", err)}
if _, err := core.Invoke("Lord", []format.Value{a}, cenv); err != nil {return fmt.Errorf("Lord (литеральный порядок): %v", err)}
if _, err := core.Invoke("Seans", []format.Value{{Kind: format.String, Text: "-"}}, cenv); err != nil {return fmt.Errorf("Seans (список сеансов): %v", err)}
if _, err := core.Invoke("Lapsus", []format.Value{a}, cenv); err != nil {return fmt.Errorf("Lapsus (ошибки в сеансе): %v", err)}
if _, err := core.Invoke("Versus", []format.Value{a, a, {Kind: format.Literal, Text: "@false"}}, cenv); err != nil {return fmt.Errorf("Versus (строка сеанса): %v", err)}
if _, err := core.Invoke("Obscura", []format.Value{{Kind: format.String, Text: "-"}}, cenv); err != nil {return fmt.Errorf("Obscura (база нераспознанных): %v", err)}
if _, err := core.Invoke("Lexis", []format.Value{a}, cenv); err != nil {return fmt.Errorf("Lexis (слова текста): %v", err)}
if _, err := core.Invoke("Frasis", []format.Value{a}, cenv); err != nil {return fmt.Errorf("Frasis (предложения текста): %v", err)}
if _, err := core.Invoke("Prcdnt", []format.Value{format.Value{Kind: format.Array, Items: []format.Value{}}}, cenv); err != nil {return fmt.Errorf("Prcdnt (ситуации процесса): %v", err)}
if _, err := core.Invoke("Lemma", []format.Value{format.Value{Kind: format.Array, Items: []format.Value{}}}, cenv); err != nil {return fmt.Errorf("Lemma (термины словарей): %v", err)}
if _, err := core.Invoke("Dispos", []format.Value{format.Value{Kind: format.Array, Items: []format.Value{}}, format.Value{Kind: format.Array, Items: []format.Value{}}}, cenv); err != nil {return fmt.Errorf("Dispos (порядок вкладок): %v", err)}
if _, err := core.Invoke("Includ", []format.Value{format.Value{Kind: format.Array, Items: []format.Value{}}}, cenv); err != nil {return fmt.Errorf("Includ (трансклюзии): %v", err)}
if _, err := core.Invoke("Synom", []format.Value{a, format.Value{Kind: format.Array, Items: []format.Value{}}, format.Value{Kind: format.Array, Items: []format.Value{}}, format.Value{Kind: format.Array, Items: []format.Value{}}}, cenv); err != nil {return fmt.Errorf("Synom (группа синонимов): %v", err)}
if _, err := core.Invoke("Prob", []format.Value{a}, cenv); err != nil {return fmt.Errorf("Prob (допустимое имя): %v", err)}
if _, err := core.Invoke("Typog", []format.Value{a, a}, cenv); err != nil {return fmt.Errorf("Typog (md в html): %v", err)}
if _, err := core.Invoke("Novus", []format.Value{{Kind: format.Integer, Text: "0"}}, cenv); err != nil {return fmt.Errorf("Novus (имя сеанса): %v", err)}
axes := append(append([]string{}, graphTypes...), "Themes")
codes := []string{}
for k := range graphCodes {codes = append(codes, k)}
for k, want := range map[string][]string{"Content": satTypes, "N-west": graphTypes, "West": graphTypes, "S-west": graphTypes, "Nord": axes, "List": codes} {
	v, err := core.Run("Spectr."+k, cenv)
	got := []string{}
	if err == nil {for _, x := range v.Items {got = append(got, x.Text)}}
	if !sameSet(got, want) {return fmt.Errorf("Spectr (значения параметров): %s — %v, в коде %v", k, got, want)}}
v, err := core.Run("Spectr.Plura", cenv)
if err != nil {return fmt.Errorf("Spectr.Plura (параметры-списки): %v", err)}
plura := map[string]bool{}
for _, x := range v.Items {plura[strings.ToLower(x.Text)] = true}
for _, t := range append(append([]string{}, graphTypes...), "Alias") {if t != "Transcl" && !plura[strings.ToLower(t)] {return fmt.Errorf("Spectr.Plura (параметры-списки): нет связи %s", t)}}; return nil }
// sameSet: те же строки без учёта порядка и регистра
func sameSet(a, b []string) bool {
if len(a) != len(b) {return false}
m := map[string]int{}
for _, x := range a {m[strings.ToLower(x)]++}
for _, x := range b {if m[strings.ToLower(x)]--; m[strings.ToLower(x)] < 0 {return false}}; return true }
