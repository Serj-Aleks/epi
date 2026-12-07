// epi/script/infra/versi.go
package main
import ("crypto/sha256"; "encoding/hex"; "fmt"; "log"; "path/filepath"; "sort"; "strings"; "time"; "epi/script/arca"; "epi/script/disp"; "epi/script/format")
// история версий концепта: версия — копия файлов концепта (.uic, спутники, img) в prtcl/historia/<Gid>/<номер>/ и versio.epi (имя на тот момент, сеанс, время, отпечаток, отметка);
// при закрытии сеанса (■, новый сеанс) — версия каждого изменившегося концепта темы; vers — отметка автора, retr — список версий
// versDir: папка истории концепта с Gid gid
func (q *Medium) versDir(gid string) string {return filepath.Join(q.themaDir(), "prtcl", "historia", gid) }
// versHash: отпечаток содержимого концепта path — файлы по имени, содержимое (sha256)
func versHash(path string) string {
h := sha256.New()
fs := conceptFiles(path, path)
sort.Slice(fs, func(i, j int) bool {return fs[i][0] < fs[j][0]})
for _, f := range fs {
	b, err := arca.Read(f[0])
	if err != nil {continue}
	rel, _ := filepath.Rel(filepath.Dir(path), f[0])
	fmt.Fprintf(h, "%s\n%d\n", filepath.ToSlash(rel), len(b)); h.Write(b)}
return hex.EncodeToString(h.Sum(nil)) }
// versList: версии в папке истории концепта dir по порядку — номера (гаусс-индексы, порядок — по значению: gidNum)
func (q *Medium) versList(dir string) []string {
es, err := arca.Catalog(dir)
if err != nil {return nil}
var out []string
num := map[string]int{}
for _, e := range es {if e.IsDir() {if n, err := q.gidNum(e.Name()); err == nil {out = append(out, e.Name()); num[e.Name()] = n}}}
sort.Slice(out, func(i, j int) bool {return num[out[i]] < num[out[j]]}); return out }
// gidHist: Gid по истории темы theme — имя концепта (строчными) → номер папки с позднейшей (по Tempus) версией под этим именем — и до переименования;
// номер папки → последнее имя в ней (строчными); наибольший номер папки — в gidMax: номер с версиями повторно не выдаётся
func (q *Medium) gidHist(theme string) (map[string]string, map[string]string, error) {
root := filepath.Join(q.themaRoot(), theme, "prtcl", "historia")
es, err := arca.Catalog(root)
if err != nil {return nil, nil, nil}
out, last, when := map[string]string{}, map[string]string{}, map[string]string{}
for _, e := range es {
	if !e.IsDir() {continue}
	n, err := q.gidNum(e.Name())
	if err != nil {return nil, nil, fmt.Errorf("%s: Gid %s: %w", root, e.Name(), err)}
	if n > q.gidMax {q.gidMax = n}
	for _, v := range q.versList(filepath.Join(root, e.Name())) {
		f := filepath.Join(root, e.Name(), v, "versio.epi")
		nm, _ := epiParam(f, "Nomen")
		t, _ := epiParam(f, "Tempus")
		if len(nm) != 1 {continue}
		k, tm := strings.ToLower(nm[0].Text), ""
		if len(t) == 1 {tm = t[0].Text}
		last[e.Name()] = k
		if out[k] == "" || tm > when[k] {out[k], when[k] = e.Name(), tm}}}; return out, last, nil }
// versSnap: версия концепта path в сеансе seans с отметкой nota; force — и без изменений (vers); ответ — номер версии, пусто — не изменились ни содержимое, ни имя
func (q *Medium) versSnap(path, seans, nota string, force bool) (string, error) {
gid := setting(path, gidName)
if gid == "" {return "", fmt.Errorf("у концепта %s нет Gid", disp.ConceptName(path, ""))}
vs, hash := q.versList(q.versDir(gid)), versHash(path)
if len(vs) > 0 && !force {
	f := filepath.Join(q.versDir(gid), vs[len(vs)-1], "versio.epi")
	h, _ := epiParam(f, "Hash")
	nm, _ := epiParam(f, "Nomen")
	if len(h) == 1 && h[0].Text == hash && len(nm) == 1 && nm[0].Text == disp.ConceptName(path, "") {return "", nil}}
n, err := q.gauss(len(vs), 3)
if err != nil {return "", err}
dir := filepath.Join(q.versDir(gid), n)
for _, f := range conceptFiles(path, path) {
	rel, _ := filepath.Rel(filepath.Dir(path), f[0])
	if err := arca.CopyFile(f[0], filepath.Join(dir, rel)); err != nil {return "", err}}
meta := []string{"Nomen : " + format.Canon([]format.Value{{Kind: format.String, Text: disp.ConceptName(path, "")}}),
	"Seans : " + format.Canon([]format.Value{{Kind: format.String, Text: seans}}),
	"Tempus : " + format.Canon([]format.Value{{Kind: format.String, Text: time.Now().Format("2006-01-02 15:04")}}),
	"Hash : " + format.Canon([]format.Value{{Kind: format.String, Text: hash}})}
if nota != "" {meta = append(meta, "Nota : "+format.Canon([]format.Value{{Kind: format.String, Text: nota}}))}
return n, arca.WriteLines(filepath.Join(dir, "versio.epi"), meta) }
// versAll: при закрытии сеанса seans — версии всех изменившихся концептов темы (первое закрытие — каждого: начало истории); ошибка — в журнал
func (q *Medium) versAll(seans string) {
n := 0
for _, p := range q.cidx {
	v, err := q.versSnap(p, seans, "", false)
	if err != nil {log.Printf("версия %s: %v", disp.ConceptName(p, ""), err); continue}
	if v != "" {n++}}
if n > 0 {log.Printf("история %s: версий %d (%s)", q.theme, n, seans)} }
// versz: vers Имя или vers [ Имя "отметка" ] — версия концепта сейчас, с отметкой автора; ответ — номер версии
func (q *Medium) versz(arg format.Value) (format.Value, bool) {
name, nota := arg, ""
if arg.Kind == format.Array && len(arg.Items) == 2 && arg.Items[1].Kind == format.String {name, nota = arg.Items[0], arg.Items[1].Text}
if q.theme == "" || name.Kind != format.Term {q.in.RawErr = fmt.Errorf("vers Имя или vers [ Имя \"отметка\" ]"); return format.Value{}, false}
p := q.cidx[strings.ToLower(name.Text)]
if p == "" {q.in.RawErr = fmt.Errorf("концепта %s в теме нет", name.Text); return format.Value{}, false}
v, err := q.versSnap(p, q.cur, nota, true)
if err != nil {q.in.RawErr = err; return format.Value{}, false}
return format.Value{Kind: format.String, Text: v}, true }
// retrz: retr Имя — версии концепта: «номер время сеанс имя — отметка» по порядку
func (q *Medium) retrz(arg format.Value) (format.Value, bool) {
if q.theme == "" || arg.Kind != format.Term {q.in.RawErr = fmt.Errorf("retr Имя"); return format.Value{}, false}
p := q.cidx[strings.ToLower(arg.Text)]
if p == "" {q.in.RawErr = fmt.Errorf("концепта %s в теме нет", arg.Text); return format.Value{}, false}
gid := setting(p, gidName)
var out []string
for _, v := range q.versList(q.versDir(gid)) {
	f := filepath.Join(q.versDir(gid), v, "versio.epi")
	get := func(k string) string {if x, ok := epiParam(f, k); ok && len(x) == 1 {return x[0].Text}; return ""}
	s := v + " " + get("Tempus") + " " + get("Seans") + " " + get("Nomen")
	if n := get("Nota"); n != "" {s += " — " + n}
	out = append(out, s)}
return strList(out), true }
