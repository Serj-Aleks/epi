// epi/script/infra/satel.go
package main
import ("encoding/json"; "fmt"; "io"; "log"; "os"; "path/filepath"; "sort"; "strings"; "epi/script/disp"; "epi/script/format")
// спутники концепта — файлы рядом с ним: то же имя, другое расширение (md, json, svg, css, xml, html, txt)
// Content — тип спутника по умолчанию (md); карточка концепта, включения {{ }}, слияние спутников при union
// satFile: файл спутника ext концепта name; "" — концепта нет или тип не спутника
func (q *Medium) satFile(name, ext string, sys bool) string {
p := q.pathOf(name, sys)
if p == "" || !has(satTypes, ext) {return ""}; return strings.TrimSuffix(p, ".uic") + "." + ext }
// satJson: json-спутник концепта path — путь от папки данных, как пишут системные фреймы (scrin)
func (q *Medium) satJson(path string) string {
rel, err := filepath.Rel(q.dir, strings.TrimSuffix(path, ".uic")+".json")
if err != nil {return ""}; return filepath.ToSlash(rel) }
// card: карточка концепта — имя, картинка, цвет, тип по умолчанию, спутники (нет — пустой список), строки-параметры, модели тела (SlotRows: g, l, r) и индекс новой модели (next), место (Locus), есть ли тело (corpus — линза E), системный ли (sdict — только чтение), ошибки последней сборки epic в коде концепта (errors)
func (q *Medium) card(name string, sys bool) map[string]any {
p := q.pathOf(name, sys)
if p == "" {return map[string]any{"found": false}}
sats := []string{}
for _, t := range satTypes {if exists(strings.TrimSuffix(p, ".uic") + "." + t) {sats = append(sats, t)}}
ct := strings.ToLower(setting(p, "Content"))
if ct == "" {ct = "md"}
lines, models := []string{}, []map[string]string{}
ms, legacy, _ := readModelsAt(p)
lines = append(append(lines, q.withInverse(conceptName(p, ""), disp.ParamLines(ms), q.inSdict(p))...), legacy...)
for _, m := range disp.SlotRows(ms) {models = append(models, map[string]string{"g": m.G, "l": m.L, "r": m.R})}
next := append(append([]disp.Model{}, ms...), disp.Model{})
_ = q.indexModels(next)
_, cm := disp.CorpusOf(ms)
c := map[string]any{"found": true, "name": q.sdictName(p), "content": ct, "sats": sats, "lines": lines, "models": models, "next": next[len(next)-1].G, "color": setting(p, "Color"), "locus": q.locus(p), "corpus": cm != nil, "system": q.inSdict(p)}
if e := q.epicErr[strings.ToLower(conceptName(p, ""))]; len(e) > 0 && !sys {c["errors"] = e}
if q.iconFile(name, sys) != "" {c["icon"] = "/api/icon?name=" + name; if sys {c["icon"] = "/api/icon?sys=1&name=" + name}}; return c }
// withInverse: строки параметров концепта name для линзы ⊞ — у связи за прямым списком вычисленный обратный «Связь : [ прямой ] [ обратный ]», связь только с обратным — «Связь : [] [ обратный ]»; системный фрейм — как есть
func (q *Medium) withInverse(name string, lines []string, sys bool) []string {
if sys {return lines}
seen := map[string]bool{}
for i, l := range lines {
	k := disp.LineKey(l)
	if _, ok := q.linkRoot(k); !ok || !disp.IsParam(l) {continue}
	seen[format.Key(k)] = true
	if inv := q.invOf(k, name); len(inv) > 0 {lines[i] = l + " " + listBlock(inv).String()}}
for _, k := range linkOrder {if inv := q.invOf(k, name); !seen[k] && len(inv) > 0 {lines = append(lines, k+" : [] "+listBlock(inv).String())}}; return lines }
// writeSat: записать спутник; прямой список Links — ссылки [[ ]] спутников md и html вместе (в ссылке не имя концепта — ошибка, Links не меняются), обратные — в памяти (writeLink); json проверяется на читаемость и перечитывает контекст темы (тело Corpus)
func (q *Medium) writeSat(name, ext, text string) error {
p := q.satFile(name, ext, false)
if p == "" {return os.ErrNotExist}
if q.inSdict(p) {return fmt.Errorf("%s — системный фрейм (sdict): спутники меняются через репозиторий", name)}
if ext == "json" && !json.Valid([]byte(text)) {return fmt.Errorf("json не читается — нужны фигурные скобки { … } вокруг пар «ключ : значение»")}
if err := os.MkdirAll(filepath.Dir(p), 0755); err != nil {return err}
if err := os.WriteFile(p, []byte(text), 0644); err != nil {return err}
if ext == "json" {q.env = disp.NewEnv(nil); if err := q.loadAliases(); err != nil {return err}; if err := q.loadConcepts(); err != nil {return err}}
if k := strings.ToLower(name); q.cidx[k] != "" {if ns := q.transcl(q.cidx[k]); len(ns) > 0 {q.tidx[k] = ns} else {delete(q.tidx, k)}}
if (ext != "md" && ext != "html") || !strings.HasPrefix(q.conceptPath(name), q.themaDir()) {return nil}
text = ""
for _, t := range []string{"md", "html"} {if b, err := os.ReadFile(q.satFile(name, t, false)); err == nil {text += string(b) + "\n"}}
v, err := q.core.Invoke("Nomin", []format.Value{{Kind: format.String, Text: text}}, q.cenv)
if err != nil {return fmt.Errorf("%v; md записан, Links не изменены", err)}
var pred []format.Value
for _, n := range v.Items {pred = append(pred, format.Value{Kind: format.Term, Text: n.Text})}; return q.writeLink(conceptName(q.conceptFile(name), ""), "Links", pred, q.themaDir(), true) }
// transcl: трансклюзии концепта по файлу p — из спутников md, html, json (в стилях и svg их нет) — системный фрейм Includ (без блоков кода, без повторов); не ответил — нет (в журнал)
func (q *Medium) transcl(p string) []string {
var ts []string
for _, t := range []string{"md", "html", "json"} {if b, err := os.ReadFile(strings.TrimSuffix(p, ".uic") + "." + t); err == nil {ts = append(ts, string(b))}}
if len(ts) == 0 {return nil}
v, err := q.core.Invoke("Includ", []format.Value{strList(ts)}, q.cenv)
if err != nil {log.Printf("Includ: %v", err); return nil}
var ns []string
for _, x := range v.Items {ns = append(ns, x.Text)}; return ns }
// indexTranscl: указатель трансклюзий темы — вычисляемая связь, в файлы не пишется
func (q *Medium) indexTranscl() {
q.tidx = map[string][]string{}
for k, p := range q.cidx {if ns := q.transcl(p); len(ns) > 0 {q.tidx[k] = ns}} }
// inclLists: прямой (кого включает) и обратный (кто включает) списки трансклюзий концепта
func (q *Medium) inclLists(name string) ([]string, []string) {
k := strings.ToLower(name)
var inv []string
for o, ns := range q.tidx {if o != k && has(ns, name) {inv = append(inv, conceptName(q.cidx[o], ""))}}
sort.Strings(inv); return q.tidx[k], inv }
// copyFile: копия файла src в dst, папки создаются (clone, import, union)
func copyFile(src, dst string) error {
if err := os.MkdirAll(filepath.Dir(dst), 0755); err != nil {return err}
in, err := os.Open(src)
if err != nil {return err}
defer in.Close()
out, err := os.Create(dst)
if err != nil {return err}
if _, err = io.Copy(out, in); err != nil {out.Close(); return err}; return out.Close() }
