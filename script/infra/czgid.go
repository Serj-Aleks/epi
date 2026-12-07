// epi/script/infra/czgid.go
package main
import ("fmt"; "log"; "os"; "path/filepath"; "strconv"; "strings"; "epi/script/arca"; "epi/script/disp"; "epi/script/format")
// Gid — постоянный номер концепта: выдача (рождение, концепт без Gid при загрузке темы), наибольший выданный — Gidmax в state.epi
// gidNew: концепту path — следующий Gid (рождение; clone — новый концепт, номер исходного заменяется); концепт темы — в reload: номер виден и в контексте
func (q *Medium) gidNew(path string) error {
g, err := q.gauss(q.gidMax+1, gidWidth)
if err != nil {return fmt.Errorf("Gid: %w", err)}
if err := q.gidPut(path, g); err != nil {return err}
q.gidMax++
if err := q.gidSave(); err != nil {return err}
if q.theme != "" && strings.HasPrefix(path, q.themaDir()+string(filepath.Separator)) {q.reload = append(q.reload, disp.ConceptName(path, ""))}; return nil }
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
// gidInit: при запуске — наибольший выданный Gid из state.epi (Gidmax); записи нет — по концептам всех тем и их истории, и записывается
func (q *Medium) gidInit() error {
q.gidMax = -1
if v, ok := epiParam(q.statePath(), gidMaxName); ok && len(v) == 1 {
	n, err := q.gidNum(v[0].Text)
	if err != nil {return fmt.Errorf("state.epi: %s %s: %w", gidMaxName, v[0].Text, err)}
	q.gidMax = n; return nil}
err := arca.Walk(q.themaRoot(), func(path string, d os.DirEntry, err error) error {
	if err != nil {return nil}
	if d.IsDir() && d.Name() == "prtcl" {return filepath.SkipDir}
	if d.IsDir() || !strings.HasSuffix(path, ".uic") {return nil}
	g := setting(path, gidName)
	if g == "" {return nil}
	n, err := q.gidNum(g)
	if err != nil {return fmt.Errorf("%s: Gid %s: %w", path, g, err)}
	if n > q.gidMax {q.gidMax = n}; return nil})
if err != nil {return err}
ts, _ := q.themes()
for _, t := range ts {if _, _, err := q.gidHist(t); err != nil {return err}}
return q.gidSave() }
// gidSave: наибольший выданный Gid — в state.epi (Gidmax)
func (q *Medium) gidSave() error {
if q.gidMax < 0 {return nil}
g, err := q.gauss(q.gidMax, gidWidth)
if err != nil {return err}; return writeEpiParam(q.statePath(), gidMaxName, []format.Value{{Kind: format.String, Text: g}}) }
// gidGive: концепту path темы theme без Gid (пришёл апдейтом или архивом) — номер из истории темы (gidHist): папка с позднейшей версией под его именем,
// если последнее имя в ней — его или концепта с последним именем в теме нет; иначе следующий (gidNew); hist — история тем, прочитанная при загрузке
func (q *Medium) gidGive(path, theme string, hist map[string][2]map[string]string) error {
h, ok := hist[theme]
if !ok {
	by, last, err := q.gidHist(theme)
	if err != nil {return err}
	h = [2]map[string]string{by, last}; hist[theme] = h}
n := strings.ToLower(disp.ConceptName(path, ""))
if g := h[0][n]; g != "" {
	idx := q.cidx
	if theme != q.theme {idx = arca.ThemeIndex(filepath.Join(q.themaRoot(), theme))}
	if l := h[1][g]; l == n || idx[l] == "" {
		if err := q.gidPut(path, g); err != nil {return err}
		h[1][g] = n; log.Printf("Gid %s: %s — из истории", g, disp.ConceptName(path, "")); return nil}}
if err := q.gidNew(path); err != nil {return err}
log.Printf("Gid %s: %s — выдан", setting(path, gidName), disp.ConceptName(path, "")); return nil }
// gidNum: номер гаусс-индекса g — Gid, номер версии (Gindx)
func (q *Medium) gidNum(g string) (int, error) {
v, err := q.core.Invoke("Gindx", []format.Value{{Kind: format.Literal, Text: "@none"}, {Kind: format.String, Text: g}}, q.cenv)
if err != nil {return 0, err}
if v.Kind != format.Integer {return 0, fmt.Errorf("не гаусс-индекс")}
return strconv.Atoi(v.Text) }
