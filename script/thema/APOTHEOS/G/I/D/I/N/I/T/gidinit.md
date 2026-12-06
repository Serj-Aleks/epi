```
// gidInit: при запуске — наибольший Gid по всем темам; концепты без Gid (давние, пришедшие апдейтом или архивом) получают номера по порядку рождения — самый старый файл концепта
func (q *Medium) gidInit() error {
q.gidMax = -1
type born struct {path string; t time.Time}
var none []born
err := arca.Walk(q.themaRoot(), func(path string, d os.DirEntry, err error) error {
	if err != nil {return nil}
	if d.IsDir() && d.Name() == "prtcl" {return filepath.SkipDir}
	if d.IsDir() || !strings.HasSuffix(path, ".uic") {return nil}
	g := setting(path, gidName)
	if g == "" {
		b := born{path, time.Now()}
		for _, f := range conceptFiles(path, path) {if st, err := arca.Info(f[0]); err == nil && st.ModTime().Before(b.t) {b.t = st.ModTime()}}
		none = append(none, b); return nil}
	n, err := q.gidNum(g)
	if err != nil {return fmt.Errorf("%s: Gid %s: %w", path, g, err)}
	if n > q.gidMax {q.gidMax = n}; return nil})
if err != nil {return err}
sort.SliceStable(none, func(i, j int) bool {if !none[i].t.Equal(none[j].t) {return none[i].t.Before(none[j].t)}; return none[i].path < none[j].path})
for _, b := range none {if err := q.gidNew(b.path); err != nil {return err}}
if len(none) > 0 {log.Printf("Gid: выдано %d, наибольший — %d", len(none), q.gidMax)}; return nil }
```
[[ConceptFiles]] [[GidName]] [[GidNew]] [[GidNum]] [[Info]] [[Medium]] [[Setting]] [[ThemaRoot]] [[Walk]]
