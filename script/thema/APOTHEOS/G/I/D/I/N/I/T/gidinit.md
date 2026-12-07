```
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
```
[[ConceptFiles]] [[ConceptName]] [[GidHist]] [[GidName]] [[GidNew]] [[GidNum]] [[GidPut]] [[Info]] [[Medium]] [[Setting]] [[ThemaRoot]] [[Themes]] [[Walk]]
