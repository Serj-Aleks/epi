// epi/script/infra/thema.go
package main
import ("errors"; "fmt"; "log"; "os"; "path/filepath"; "regexp"; "sort"; "strings"; "epi/script/disp"; "epi/script/format")
// темы автора: тема — папка thema/<Имя> с протоколом prtcl и концептами (путь из букв имени, строки «Параметр : предикация»)
// активная тема одна, системный лексикон lexic — общий
// themaRoot, themaDir: папка тем и папка активной темы
func (q *Medium) themaRoot() string { return filepath.Join(q.dir, "thema") }
func (q *Medium) themaDir() string  { return filepath.Join(q.themaRoot(), q.theme) }
// themes: имена тем по алфавиту
func (q *Medium) themes() ([]string, error) {
es, err := os.ReadDir(q.themaRoot())
if os.IsNotExist(err) {return nil, nil}
if err != nil {return nil, err}
var ts []string
for _, e := range es {if e.IsDir() {ts = append(ts, e.Name())}}
sort.Slice(ts, func(i, j int) bool {return q.aLess(ts[i], ts[j])}); return ts, nil }
// checkName: имя темы или концепта — правило допустимого имени (с прописной, до 64 знаков, без пробелов и разделителей пути) — системный фрейм Prob; ошибка — его текст
func (q *Medium) checkName(name string) error {
v, err := q.core.Invoke("Prob", []format.Value{{Kind: format.String, Text: name}}, q.cenv)
if err != nil {return err}
if v.Kind == format.String {return errors.New(v.Text)}; return nil }
// themeExists: имя занято (без учёта регистра)
func (q *Medium) themeExists(name string) (string, bool) {
ts, _ := q.themes()
for _, t := range ts {if format.SameTerm(t, name) {return t, true}}; return "", false }
// createTheme: новая тема с протоколом prtcl
func (q *Medium) createTheme(name string) error {
if err := q.checkName(name); err != nil {return err}
if t, ok := q.themeExists(name); ok {return fmt.Errorf("тема %s уже есть", t)}
if err := os.MkdirAll(filepath.Join(q.themaRoot(), name, "prtcl"), 0755); err != nil {return err}; return q.switchTheme(name) }
// renameTheme: переименование папки темы; ссылок на имя темы внутри нет; у активной темы — указатель концептов и контекст заново (путь файлов другой, имя может стать или перестать быть системной темой)
func (q *Medium) renameTheme(old, name string) error {
if err := q.checkName(name); err != nil {return err}
cur, ok := q.themeExists(old)
if !ok {return fmt.Errorf("темы %s нет", old)}
if t, ok := q.themeExists(name); ok && t != cur {return fmt.Errorf("тема %s уже есть", t)}
if err := os.Rename(filepath.Join(q.themaRoot(), cur), filepath.Join(q.themaRoot(), name)); err != nil {return err}
if q.theme != cur {return nil}
q.theme = name; q.indexConcepts()
q.env = disp.NewEnv(nil)
if err := q.loadAliases(); err != nil {return err}; return q.loadConcepts() }
// switchTheme: тема активна — контекст заново (системные алиасы и концепты темы), база нераспознанных темы, последний открытый сеанс; тема не загрузилась — назад к прежней теме и её сеансу, ответ — ошибка
func (q *Medium) switchTheme(name string) error {
pt, pc := q.theme, q.cur
back := func(err error) error {
	q.theme = ""
	if pt != "" && pt != name && q.switchTheme(pt) == nil && pc != "" && pc != q.cur && exists(q.seans(pc)) {q.switchTo(pc)}; return err}
q.theme, q.cur, q.closed, q.turns = name, "", false, nil
q.indexConcepts()
q.in.Unknown = nil
if err := q.loadIgnor(); err != nil {return back(err)}
q.env = disp.NewEnv(nil)
if err := q.loadAliases(); err != nil {return back(err)}
if err := q.loadConcepts(); err != nil {return back(err)}
ss, err := q.list()
if err != nil {return err}
for _, s := range ss {if !s.Closed {return q.switchTo(s.Name)}}; q.saveState(); return nil }
// startTheme: при запуске — тема и сеанс из state.epi, иначе тема последнего открытого сеанса, иначе первая; тем нет — ни одной;
// тема не загрузилась — в терминал, дальше следующая; не загрузилась ни одна — сервер без темы
func (q *Medium) startTheme() error {
ts, err := q.themes()
if err != nil || len(ts) == 0 {return err}
if t, s, p := q.loadState(); t != "" {
	if cur, ok := q.themeExists(t); ok {
		if err := q.switchTheme(cur); err == nil {
			if s != "" && s != q.cur && exists(q.seans(s)) {if err := q.switchTo(s); err != nil {return err}}
			if s == q.cur && !q.resumePendens() && p != nil {q.interrupted(p[0], p[1]); q.saveState()}; return nil} else {log.Printf("тема %s не загрузилась: %v", cur, err); q.theme = ""}}}
best, last := ts[0], ""
for _, t := range ts {
	q.theme = t
	ss, err := q.list()
	if err != nil {return err}
	for _, s := range ss {if !s.Closed && s.Name > last {best, last = t, s.Name}}}
for i, t := range append([]string{best}, ts...) {
	if i > 0 && t == best {continue}
	if err = q.switchTheme(t); err == nil {return nil}
	log.Printf("тема %s не загрузилась: %v", t, err); q.theme = ""}; return nil }
// statePath, saveState, loadState: state.epi — тема и сеанс, где автор остановился; Pendens — вопрос, ждущий ответа: [ "предикация и оставшиеся в строке" "вопрос" ]
func (q *Medium) statePath() string {return filepath.Join(q.dir, "state.epi") }
// pendensPath: pendens.uic — рядом со state.epi (savePendens)
func (q *Medium) pendensPath() string {return filepath.Join(q.dir, "pendens.uic") }
func (q *Medium) saveState() {
str := func(t string) string {return format.Value{Kind: format.String, Text: t}.String()}
ls := []string{"Thema : " + str(q.theme), "Seans : " + str(q.cur)}
if q.pRest != "" {ls = append(ls, "Pendens : "+format.Canon([]format.Value{strList([]string{q.pRest, q.pQuest})}))}
writeLines(q.statePath(), ls) }
func (q *Medium) loadState() (string, string, []string) {
t, s, p := "", "", []string(nil)
b, err := os.ReadFile(q.statePath())
if err != nil {return "", "", nil}
for _, vs := range disp.EpiLines(b) {
	if !isEpiParam(vs) || len(vs) != 3 {continue}
	switch v := vs[2]; vs[0].Text {
	case "Thema": t = v.Text
	case "Seans": s = v.Text
	case "Pendens": if len(v.Items) == 2 {p = []string{v.Items[0].Text, v.Items[1].Text}}}}; return t, s, p }
// indexConcepts: указатель концептов темы
func (q *Medium) indexConcepts() {q.cidx = themeIndex(q.themaDir()); q.indexTranscl() }
// themeIndex: указатель концептов темы в папке dir — имя (строчными) → файл
func themeIndex(dir string) map[string]string {
idx := map[string]string{}
filepath.WalkDir(dir, func(path string, d os.DirEntry, err error) error {
	if err != nil {return nil}
	if d.IsDir() && d.Name() == "prtcl" {return filepath.SkipDir}
	if !d.IsDir() && strings.HasSuffix(path, ".uic") {idx[strings.ToLower(strings.TrimSuffix(d.Name(), ".uic"))] = path}; return nil}); return idx }
// loadIgnor: база нераспознанных темы — системный фрейм Obscura (строка на предикацию, нечитаемое — строкой)
func (q *Medium) loadIgnor() error {
v, err := q.core.Invoke("Obscura", []format.Value{{Kind: format.String, Text: q.theme}}, q.cenv)
if err != nil {return fmt.Errorf("системный фрейм Obscura (база нераспознанных) не ответил: %v", err)}
for _, u := range v.Items {q.in.Unknown = append(q.in.Unknown, u.Text)}; return nil }
// themeIcon: картинка темы — <тема>/<Тема>.svg или <тема>/img/<Тема>.png|…
func (q *Medium) themeIcon(name string) string {
dir := filepath.Join(q.themaRoot(), name)
for _, n := range []string{name, strings.ToLower(name)} {
	if p := filepath.Join(dir, n+".svg"); exists(p) {return p}
	for _, e := range []string{"png", "jpg", "jpeg", "webp", "gif", "ico"} {if p := filepath.Join(dir, "img", n+"."+e); exists(p) {return p}}}; return "" }
// themesInfo: темы для карточки темы — имя, картинка, число концептов, таксонов, спутников и сеансов, последний сеанс
func (q *Medium) themesInfo() []map[string]any {
ts, _ := q.themes()
out := []map[string]any{}
for _, t := range ts {
	dir := filepath.Join(q.themaRoot(), t)
	nc, nt, ns, nm, last := 0, 0, 0, 0, ""
	filepath.WalkDir(dir, func(path string, d os.DirEntry, err error) error {
		if err != nil {return nil}
		if d.IsDir() && d.Name() == "prtcl" {
			es, _ := os.ReadDir(path)
			for _, e := range es {if strings.HasPrefix(e.Name(), "seans-") {nm++; if e.Name() > last {last = e.Name()}}}; return filepath.SkipDir}
		if d.IsDir() || filepath.Dir(path) == dir {return nil}
		if strings.HasSuffix(path, ".uic") {nc++; if setting(path, "Rank") != "" {nt++}} else {ns++}; return nil})
	r := map[string]any{"name": t, "concepts": nc, "taxa": nt, "sats": ns, "seans": nm, "last": strings.TrimSuffix(strings.TrimPrefix(last, "seans-"), ".epi")}
	if q.themeIcon(t) != "" {r["icon"] = "/api/themeicon?name=" + t}
	out = append(out, r)}; return out }
// toEpi: разовый перенос в .epi (04.12.2026) — сеансы (ошибка «-> !» → «-> mistk»), ignor, incog тем, state, словари лексикона preposit, numer, xdict, defnt; прежние тесты proba/*.uic (пришли .epi) убираются; права сохраняются (закрытый сеанс — только чтение); убрать, когда переведены обе машины
func toEpi(dir string) {
conv := func(src string, fn func(string) string) {
	dst := strings.TrimSuffix(src, ".uic") + ".epi"
	st, err := os.Stat(src)
	if err != nil || exists(dst) {return}
	b, err := os.ReadFile(src)
	if err == nil {err = os.WriteFile(dst, []byte(fn(string(b))), 0644)}
	if err == nil {err = os.Chmod(dst, st.Mode().Perm())}
	if err == nil {err = os.Remove(src)}
	if err != nil {log.Printf("перенос в .epi %s: %v", src, err); return}
	log.Printf("перенесено в .epi: %s", dst)}
bang := regexp.MustCompile(`(?m)^(.*)-> ! `)
seans := func(t string) string {return bang.ReplaceAllString(t, "$1-> mistk ")}
same := func(t string) string {return t}
params := func(t string) string {
	ms, legacy, err := disp.ReadModels([]byte(t))
	if err != nil || len(ms) == 0 {return t}
	return strings.Join(append(disp.ParamLines(ms), legacy...), "\n") + "\n"}
state := func(t string) string {
	var ls []string
	for _, l := range strings.Split(t, "\n") {
		k, v, _ := strings.Cut(l, " : ")
		switch v = strings.TrimSpace(v); k {
		case "Thema": l = k + " : " + format.Value{Kind: format.String, Text: v}.String()
		case "Seans": l = k + " : " + format.Value{Kind: format.String, Text: strings.TrimSuffix(v, ".uic") + ".epi"}.String()}
		if strings.TrimSpace(l) != "" {ls = append(ls, l)}}
	return strings.Join(ls, "\n") + "\n"}
conv(filepath.Join(dir, "state.uic"), state)
ps, _ := filepath.Glob(filepath.Join(dir, "thema", "*", "prtcl", "*.uic"))
for _, p := range ps {
	switch b := filepath.Base(p); {
	case strings.HasPrefix(b, "seans-"): conv(p, seans)
	case b == "ignor.uic": conv(p, same)
	case b == "incog.uic": conv(p, params)}}
old, _ := filepath.Glob(filepath.Join(dir, "proba", "*.uic"))
for _, p := range old {if exists(strings.TrimSuffix(p, ".uic") + ".epi") {os.Remove(p)}}
for _, c := range []string{"preposit", "numer", "xdict", "defnt"} {
	filepath.WalkDir(filepath.Join(dir, "lexic", c), func(p string, d os.DirEntry, err error) error {
		if err == nil && !d.IsDir() && strings.HasSuffix(p, ".uic") {conv(p, params)}; return nil})} }
