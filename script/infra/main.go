// epi/script/infra/main.go
package main
import ("encoding/json"; "flag"; "fmt"; "log"; "net/http"; "os"; "path/filepath"; "runtime"; "strconv"; "strings"; "time"; "epi/script/arca"; "epi/script/disp"; "epi/script/format")
// сервер панели — интерфейс среды: строка предикаций в браузере, ответ диспетчера — следующей строкой диалога
// данные в папке script: sdict — системный словарь: системные фреймы и описания интерпретаторов (с кодом, апдейт заменяет), lexic — лексикон, thema — темы автора (концепты и протокол prtcl)
// запуск из папки script: go run ./infra [-addr localhost:5832]
// open: среда — интерпретатор ядра с системными фреймами sdict (нет Sdir — ошибка запуска), фреймы-интерпретаторы (их препозиции — в sdict, Prepos), транслятор trans, препозиции без вычисления операнда
// (nexus, qwest, qwizt, clone, rename, import, union); фреймы автора — в теме, определения препозиций — общие
// для всех тем (имя интерпретатора — не определение); контекст — определения препозиций и концепты темы
func open(dir string) (*Medium, error) {
q := &Medium{dir: dir}
q.core, q.cenv = disp.New(coreLimit, nil), disp.NewEnv(nil)
q.core.Root = dir
if err := q.loadConceptsIn(q.core, q.cenv, filepath.Join(dir, "sdict")); err != nil {return nil, err}
if err := sdictCheck(q.core, q.cenv); err != nil {return nil, fmt.Errorf("системный фрейм %v в папке sdict — без него ядро не работает; папка sdict приходит с апдейтом, обновите script", err)}
q.in = disp.New(limit, func(string) bool { return false })
q.in.FrameOf("trans").Kernel["trans"] = q.trans
q.in.Root = q.dir
q.in.Raw = map[string]func(format.Value) (format.Value, bool){"nexus": q.nexus, "qwest": q.qwest, "clone": q.clone, "rename": q.rename, "qwizt": q.qwizt, "import": q.importz, "union": q.union, "radix": q.radix, "epic": q.epicz, "vers": q.versz, "retr": q.retrz, "metr": q.metr, "mappa": q.mappaz}
q.in.OnParam = q.writeConcept
q.in.OnFrame = func(name string, body []format.Value) {if err := q.writeBody(name, body); err != nil {log.Print(err)}}
q.in.OnPrepDef = func(name, target string) {
	if q.in.FrameOf(name) != nil {return}
	if err := arca.WriteLines(q.frameFile("preposit", name), []string{name + " : " + target}); err != nil {log.Print(err)}}
q.env = disp.NewEnv(nil)
if err := q.loadPrepDefs(); err != nil {return nil, err}
if err := q.gidInit(); err != nil {return nil, fmt.Errorf("Gid: %w", err)}
if err := q.startTheme(); err != nil {return nil, err}; return q, nil }
// serve: запросы панели /api/…; sdict — системные фреймы, sdict/update (POST) — sdict из репозитория, sdicticon — иконка S; Choice — ответ на вопрос с выбором, Ext — тип спутника
// situation: Text — «объект препозиция объект»; sat: GET читает спутник, POST пишет; запись спутника и ситуации, создание и переименование темы — строкой в сеанс (annal: хроника, без содержания); img — <папка концепта>/img/<файл>, без name — <тема>/img/<файл>
// icon с theme — концепт другой темы (qwizt); в новой теме сразу открывается сеанс; закрытый сеанс — файл только для чтения
// запрос дольше 10 с — стеки всех горутин в hang.txt папки script (диагностика зависания)
func (q *Medium) serve(w http.ResponseWriter, req *http.Request) {
w.Header().Set("Content-Type", "application/json")
q.mu.Lock()
defer q.mu.Unlock()
done := make(chan struct{})
defer close(done)
go func(path string) {select {
	case <-done:
	case <-time.After(10 * time.Second):
		buf := make([]byte, 1<<20)
		n := runtime.Stack(buf, true)
		os.WriteFile(filepath.Join(q.dir, "hang.txt"), append([]byte(time.Now().Format("2006-01-02 15:04:05")+" "+path+"\n"), buf[:n]...), 0644)
		log.Printf("запрос %s висит больше 10 с — стеки в hang.txt", path)}}(req.URL.Path)
var body struct {
	Text   string `json:"text"`
	To     string `json:"to"`
	Answer bool   `json:"answer"`
	Choice string `json:"choice"`
	Name   string `json:"name"`
	Ext    string `json:"ext"`}
if req.Method != http.MethodGet {if err := json.NewDecoder(req.Body).Decode(&body); err != nil {http.Error(w, err.Error(), http.StatusBadRequest); return}}
fail := func(code int, msg string) { http.Error(w, msg, code) }
if req.URL.Path == "/api/nexus" {json.NewEncoder(w).Encode(q.nexusGraph(req.URL.Query().Get("name"), req.URL.Query().Get("sys") == "1")); return}
if req.URL.Path == "/api/card" {json.NewEncoder(w).Encode(q.card(req.URL.Query().Get("name"), req.URL.Query().Get("sys") == "1")); return}
if req.URL.Path == "/api/qwest" {json.NewEncoder(w).Encode(q.qwestFind(req.URL.Query().Get("q"))); return}
if req.URL.Path == "/api/find" {json.NewEncoder(w).Encode(q.findIn(req.URL.Query().Get("name"), req.URL.Query().Get("q"))); return}
if req.URL.Path == "/api/qwizt" {json.NewEncoder(w).Encode(q.qwizFind(req.URL.Query().Get("q"))); return}
if req.URL.Path == "/api/radix" {json.NewEncoder(w).Encode(q.radixFind(req.URL.Query().Get("q"))); return}
if req.URL.Path == "/api/taxa" {json.NewEncoder(w).Encode(q.taxa()); return}
if req.URL.Path == "/api/params" {json.NewEncoder(w).Encode(q.params()); return}
if req.URL.Path == "/api/pvalues" {json.NewEncoder(w).Encode(q.paramValues()); return}
if req.URL.Path == "/api/dict" {json.NewEncoder(w).Encode(q.dict(req.URL.Query().Get("name"))); return}
if req.URL.Path == "/api/themes" {json.NewEncoder(w).Encode(q.themesInfo()); return}
if req.URL.Path == "/api/sdict" {json.NewEncoder(w).Encode(q.sdictList()); return}
if req.URL.Path == "/api/sdicticon" {p := filepath.Join(q.dir, "sdict", "sdict.svg"); if !arca.Exists(p) {http.NotFound(w, req); return}; w.Header().Del("Content-Type"); http.ServeFile(w, req, p); return}
if req.URL.Path == "/api/themeicon" {n := req.URL.Query().Get("name"); if _, ok := q.themeExists(n); !ok || q.themeIcon(n) == "" {http.NotFound(w, req); return}; w.Header().Del("Content-Type"); http.ServeFile(w, req, q.themeIcon(n)); return}
if req.URL.Path == "/api/process" {json.NewEncoder(w).Encode(q.process(req.URL.Query().Get("name"))); return}
if req.URL.Path == "/api/corpus" {a := map[string]string{}; for k, v := range req.URL.Query() {if r, ok := strings.CutPrefix(k, "a."); ok && len(v) > 0 {a[r] = v[0]}}; json.NewEncoder(w).Encode(q.corpus(req.URL.Query().Get("name"), a, req.URL.Query().Get("sys") == "1")); return}
if req.URL.Path == "/api/children" {json.NewEncoder(w).Encode(q.children(req.URL.Query().Get("name"), req.URL.Query().Get("tabs") != "")); return}
if req.URL.Path == "/api/situation" {
	f := strings.Fields(body.Text)
	if len(f) != 3 {fail(http.StatusBadRequest, "ситуация — три терма: объект, препозиция, объект"); return}
	if err := q.situation(body.Name, f[0], f[1], f[2]); err != nil {fail(http.StatusBadRequest, err.Error()); return}
	q.annal(Turn{Pred: body.Name + " sit " + strconv.Quote(strings.Join(f, " ")), Answer: `"записана"`})
	json.NewEncoder(w).Encode(q.process(body.Name)); return}
if req.URL.Path == "/api/sat" {
	if req.Method == http.MethodGet {
		p := q.satFile(req.URL.Query().Get("name"), req.URL.Query().Get("ext"), req.URL.Query().Get("sys") == "1")
		b, err := arca.Read(p)
		if p == "" || err != nil && !os.IsNotExist(err) {fail(http.StatusNotFound, "нет спутника"); return}
		out := map[string]string{"text": string(b)}
		if req.URL.Query().Get("html") != "" && req.URL.Query().Get("ext") == "md" {
			v, err := q.core.Invoke("Typog", []format.Value{{Kind: format.String, Text: string(b)}, {Kind: format.String, Text: disp.ConceptName(q.pathOf(req.URL.Query().Get("name"), req.URL.Query().Get("sys") == "1"), "")}}, q.cenv)
			if err != nil {fail(http.StatusInternalServerError, "Typog: "+err.Error()); return}
			out["html"] = v.Text}
		json.NewEncoder(w).Encode(out); return}
	ch, err := q.writeSat(body.Name, body.Ext, body.Text)
	if err != nil {fail(http.StatusBadRequest, err.Error()); return}
	if ch {q.annal(Turn{Pred: body.Name + "." + body.Ext, Answer: `"правлен"`})}
	json.NewEncoder(w).Encode(q.card(body.Name, false)); return}
if req.URL.Path == "/api/img" {
	n, f, dir := req.URL.Query().Get("name"), req.URL.Query().Get("f"), q.themaDir()
	if n != "" {p := q.conceptPath(n); if p == "" {http.NotFound(w, req); return}; dir = filepath.Dir(p)}
	if f == "" || f != filepath.Base(f) {http.NotFound(w, req); return}
	w.Header().Del("Content-Type"); http.ServeFile(w, req, filepath.Join(dir, "img", f)); return}
if req.URL.Path == "/api/icon" {
	p := q.iconFile(req.URL.Query().Get("name"), req.URL.Query().Get("sys") == "1")
	if t := req.URL.Query().Get("theme"); t != "" && t != q.theme {p = q.iconOther(t, req.URL.Query().Get("name"))}
	if p == "" {http.NotFound(w, req); return}
	w.Header().Del("Content-Type"); http.ServeFile(w, req, p); return}
if q.pending != nil && req.URL.Path != "/api/answer" && req.URL.Path != "/api/state" {fail(http.StatusConflict, "ждёт ответа на вопрос"); return}
if req.URL.Path == "/api/sdict/update" && req.Method == http.MethodPost {n, err := q.sdictUpdate(); if err != nil {fail(http.StatusBadGateway, err.Error()); return}; json.NewEncoder(w).Encode(map[string]any{"frames": n, "list": q.sdictList()}); return}
switch req.URL.Path {
case "/api/state":
	json.NewEncoder(w).Encode(q.state())
case "/api/thema/new":
	if err := q.createTheme(strings.TrimSpace(body.Name)); err != nil {fail(http.StatusBadRequest, err.Error()); return}
	if q.cur == "" {
		if err := q.newSeans(); err != nil {fail(http.StatusConflict, err.Error()); return}}
	q.annal(Turn{Pred: "thema " + strconv.Quote(q.theme), Answer: `"создана"`})
	json.NewEncoder(w).Encode(q.state())
case "/api/thema/open":
	t, ok := q.themeExists(body.Name)
	if !ok {fail(http.StatusNotFound, "нет такой темы"); return}
	if err := q.switchTheme(t); err != nil {fail(http.StatusInternalServerError, err.Error()); return}
	json.NewEncoder(w).Encode(q.state())
case "/api/thema/rename":
	if err := q.renameTheme(body.Name, strings.TrimSpace(body.To)); err != nil {fail(http.StatusBadRequest, err.Error()); return}
	q.annal(Turn{Pred: "thema " + strconv.Quote(body.Name) + " " + strconv.Quote(strings.TrimSpace(body.To)), Answer: `"переименована"`})
	json.NewEncoder(w).Encode(q.state())
case "/api/new":
	if q.theme == "" {fail(http.StatusConflict, "темы нет: сначала создайте тему"); return}
	if err := q.newSeans(); err != nil {fail(http.StatusConflict, err.Error()); return}
	json.NewEncoder(w).Encode(q.state())
case "/api/open":
	if filepath.Base(body.Name) != body.Name || !strings.HasPrefix(body.Name, "seans-") {fail(http.StatusBadRequest, "нет такого сеанса"); return}
	if err := q.switchTo(body.Name); err != nil {fail(http.StatusNotFound, err.Error()); return}
	json.NewEncoder(w).Encode(q.state())
case "/api/close":
	if q.cur == "" || q.closed {fail(http.StatusConflict, "открытого сеанса нет"); return}
	q.versAll(q.cur)
	if err := arca.Lock(q.seans(q.cur)); err != nil {fail(http.StatusInternalServerError, err.Error()); return}
	q.closed = true
	json.NewEncoder(w).Encode(q.state())
case "/api/eval":
	text := strings.TrimSpace(body.Text)
	if q.cur == "" || q.closed {fail(http.StatusConflict, "открытого сеанса нет"); return}
	if text == "" {fail(http.StatusBadRequest, "пусто"); return}
	q.pPred = text
	json.NewEncoder(w).Encode(q.wait(q.start(text)))
case "/api/answer":
	if q.pending == nil {fail(http.StatusConflict, "вопроса нет"); return}
	r := q.pending
	a := map[bool]string{true: "y", false: "n"}[body.Answer]
	if body.Choice != "" {a = body.Choice}
	r.answers <- a
	json.NewEncoder(w).Encode(q.wait(r))
default:
	http.NotFound(w, req)} }
// main: сервер панели — из папки script
func main() {
addr := flag.String("addr", "localhost:5832", "адрес")
flag.Parse()
dir, err := os.Getwd()
if err != nil {log.Fatal(err)}
if _, err := os.Stat(filepath.Join(dir, "go.mod")); err != nil {log.Fatal("запуск — из папки script: go run ./infra")}
q, err := open(dir)
if err != nil {log.Fatal(err)}
http.HandleFunc("/api/", q.serve)
http.Handle("/", noCache(http.FileServer(http.FS(page))))
log.Printf("script: http://%s (данные: %s)", *addr, dir)
log.Fatal(http.ListenAndServe(*addr, nil)) }
// noCache: страница панели всегда свежая — браузер не берёт прежние стили и код из кэша после обновления
func noCache(h http.Handler) http.Handler {return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {w.Header().Set("Cache-Control", "no-cache"); h.ServeHTTP(w, r)}) }
