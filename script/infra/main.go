// epi/script/infra/main.go
package main
import ("encoding/json"; "flag"; "fmt"; "log"; "net"; "net/http"; "os"; "os/exec"; "path/filepath"; "runtime"; "strings"; "time"; "epi/script/disp"; "epi/script/format")
// сервер панели — интерфейс среды: строка предикаций в браузере, ответ диспетчера — следующей строкой диалога
// данные в папке script: sdict — системный словарь: системные фреймы и описания интерпретаторов (с кодом, апдейт заменяет), lexic — лексикон, thema — темы автора (концепты и протокол prtcl)
// запуск из папки script: go run ./infra [-addr localhost:5832]
// open: среда — интерпретатор ядра с системными фреймами sdict (нет Sdir — ошибка запуска), фреймы-интерпретаторы (их препозиции — в sdict, Prepos), транслятор trans, препозиции без вычисления операнда
// (nexus, qwest, qwizt, clone, rename, import, union); фреймы автора — в теме, алиасы препозиций — общие
// для всех тем (имя интерпретатора не алиас); контекст — системные алиасы и концепты темы
func open(dir string) (*Medium, error) {
q := &Medium{dir: dir}
q.core, q.cenv = disp.New(coreLimit, nil), disp.NewEnv(nil)
q.core.Root = dir
if err := q.loadConceptsIn(q.core, q.cenv, filepath.Join(dir, "sdict")); err != nil {return nil, err}
if err := sdictCheck(q.core, q.cenv); err != nil {return nil, fmt.Errorf("системный фрейм %v в папке sdict — без него ядро не работает; папка sdict приходит с апдейтом, обновите script", err)}
q.in = disp.New(limit, func(string) bool { return false })
q.in.FrameOf("trans").Kernel["trans"] = q.trans
q.in.Root = q.dir
q.in.Raw = map[string]func(format.Value) (format.Value, bool){"nexus": q.nexus, "qwest": q.qwest, "clone": q.clone, "rename": q.rename, "qwizt": q.qwizt, "import": q.importC, "union": q.union, "radix": q.radix, "epic": q.epicC}
q.in.OnParam = q.writeConcept
q.in.OnFrame = func(name string, body []format.Value) {if err := q.writeBody(name, body); err != nil {log.Print(err)}}
q.in.OnAlias = func(name, target string) {
	if q.in.FrameOf(name) != nil {return}
	if err := writeLines(q.frameFile("preposit", name), []string{name + " : " + target}); err != nil {log.Print(err)}}
q.env = disp.NewEnv(nil)
if err := q.loadAliases(); err != nil {return nil, err}
if err := q.startTheme(); err != nil {return nil, err}; return q, nil }
// serve: запросы панели /api/…; sdict — системные фреймы, sdict/update (POST) — sdict из репозитория, sdicticon — иконка S; Choice — ответ на вопрос с выбором, Ext — тип спутника
// situation: Text — «объект препозиция объект»; sat: GET читает спутник, POST пишет; img — <папка концепта>/img/<файл>, без name — <тема>/img/<файл>
// icon с theme — концепт другой темы (qwizt); в новой теме сразу открывается сеанс; закрытый сеанс — файл только для чтения
// запрос дольше 10 с — стеки всех горутин в hang.txt папки script (диагностика зависания); epic записал новый код — после ответа перезапуск (restartWith)
func (q *Medium) serve(w http.ResponseWriter, req *http.Request) {
w.Header().Set("Content-Type", "application/json")
defer func() {if bin := q.restart; bin != "" {q.restart = ""; go func() {time.Sleep(300 * time.Millisecond); restartWith(bin)}()}}()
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
if req.URL.Path == "/api/sdicticon" {p := filepath.Join(q.dir, "sdict", "sdict.svg"); if !exists(p) {http.NotFound(w, req); return}; w.Header().Del("Content-Type"); http.ServeFile(w, req, p); return}
if req.URL.Path == "/api/themeicon" {n := req.URL.Query().Get("name"); if _, ok := q.themeExists(n); !ok || q.themeIcon(n) == "" {http.NotFound(w, req); return}; w.Header().Del("Content-Type"); http.ServeFile(w, req, q.themeIcon(n)); return}
if req.URL.Path == "/api/process" {json.NewEncoder(w).Encode(q.process(req.URL.Query().Get("name"))); return}
if req.URL.Path == "/api/corpus" {a := map[string]string{}; for k, v := range req.URL.Query() {if r, ok := strings.CutPrefix(k, "a."); ok && len(v) > 0 {a[r] = v[0]}}; json.NewEncoder(w).Encode(q.corpus(req.URL.Query().Get("name"), a, req.URL.Query().Get("sys") == "1")); return}
if req.URL.Path == "/api/children" {json.NewEncoder(w).Encode(q.children(req.URL.Query().Get("name"), req.URL.Query().Get("tabs") != "")); return}
if req.URL.Path == "/api/situation" {
	f := strings.Fields(body.Text)
	if len(f) != 3 {fail(http.StatusBadRequest, "ситуация — три слова: объект, препозиция, объект"); return}
	if err := q.situation(body.Name, f[0], f[1], f[2]); err != nil {fail(http.StatusBadRequest, err.Error()); return}
	json.NewEncoder(w).Encode(q.process(body.Name)); return}
if req.URL.Path == "/api/sat" {
	if req.Method == http.MethodGet {
		p := q.satFile(req.URL.Query().Get("name"), req.URL.Query().Get("ext"), req.URL.Query().Get("sys") == "1")
		b, err := os.ReadFile(p)
		if p == "" || err != nil && !os.IsNotExist(err) {fail(http.StatusNotFound, "нет спутника"); return}
		out := map[string]string{"text": string(b)}
		if req.URL.Query().Get("html") != "" && req.URL.Query().Get("ext") == "md" {
			v, err := q.core.Invoke("Typog", []format.Value{{Kind: format.String, Text: string(b)}, {Kind: format.String, Text: conceptName(q.pathOf(req.URL.Query().Get("name"), req.URL.Query().Get("sys") == "1"), "")}}, q.cenv)
			if err != nil {fail(http.StatusInternalServerError, "Typog: "+err.Error()); return}
			out["html"] = v.Text}
		json.NewEncoder(w).Encode(out); return}
	if err := q.writeSat(body.Name, body.Ext, body.Text); err != nil {fail(http.StatusBadRequest, err.Error()); return}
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
	json.NewEncoder(w).Encode(q.state())
case "/api/thema/open":
	t, ok := q.themeExists(body.Name)
	if !ok {fail(http.StatusNotFound, "нет такой темы"); return}
	if err := q.switchTheme(t); err != nil {fail(http.StatusInternalServerError, err.Error()); return}
	json.NewEncoder(w).Encode(q.state())
case "/api/thema/rename":
	if err := q.renameTheme(body.Name, strings.TrimSpace(body.To)); err != nil {fail(http.StatusBadRequest, err.Error()); return}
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
	if err := os.Chmod(q.seans(q.cur), 0444); err != nil {fail(http.StatusInternalServerError, err.Error()); return}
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
// main: сервер панели — из папки script; запущен из терминала (нет EPI_SERVER) — сторож (supervise), сервер — его дочерний процесс; адрес занят (прежний сервер ещё не вышел) — ждёт до 10 с
func main() {
addr := flag.String("addr", "localhost:5832", "адрес")
flag.Parse()
if os.Getenv("EPI_SERVER") != "1" {os.Exit(supervise())}
dir, err := os.Getwd()
if err != nil {log.Fatal(err)}
if _, err := os.Stat(filepath.Join(dir, "go.mod")); err != nil {log.Fatal("запуск — из папки script: go run ./infra")}
q, err := open(dir)
if err != nil {log.Fatal(err)}
http.HandleFunc("/api/", q.serve)
http.Handle("/", noCache(http.FileServer(http.FS(page))))
log.Printf("script: http://%s (данные: %s)", *addr, dir)
ln, err := net.Listen("tcp", *addr)
for i := 0; err != nil && i < 50; i++ {time.Sleep(200 * time.Millisecond); ln, err = net.Listen("tcp", *addr)}
if err != nil {log.Fatal(err)}
log.Fatal(http.Serve(ln, nil)) }
// supervise: сторож в терминале — сервер (тот же исполняемый, EPI_SERVER=1) дочерним процессом с тем же выводом; сервер вышел с кодом 3 (epic записал новый код и собрал сервер, путь — в файле EPI_NEXT) — запускается новый,
// иначе сторож выходит с кодом сервера; Ctrl+C останавливает обоих — сторож остаётся на переднем плане терминала
func supervise() int {
bin, err := os.Executable()
if err != nil {log.Print(err); return 1}
nf, err := os.CreateTemp("", "epi-next-")
if err != nil {log.Print(err); return 1}
next := nf.Name()
nf.Close()
defer os.Remove(next)
for {
	c := exec.Command(bin, os.Args[1:]...)
	c.Env = append(os.Environ(), "EPI_SERVER=1", "EPI_NEXT="+next)
	c.Stdin, c.Stdout, c.Stderr = os.Stdin, os.Stdout, os.Stderr
	err := c.Run()
	if c.ProcessState == nil {log.Print(err); return 1}
	if code := c.ProcessState.ExitCode(); code != 3 {return code}
	b, err := os.ReadFile(next)
	if err != nil || len(b) == 0 {log.Printf("перезапуск: нет пути нового сервера"); return 1}
	bin = string(b)}}
// noCache: страница панели всегда свежая — браузер не берёт прежние стили и код из кэша после обновления
func noCache(h http.Handler) http.Handler {return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {w.Header().Set("Cache-Control", "no-cache"); h.ServeHTTP(w, r)}) }
