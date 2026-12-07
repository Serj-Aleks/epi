```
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
```
[[EpiParam]] [[GidHist]] [[GidMaxName]] [[GidName]] [[GidNum]] [[GidSave]] [[Medium]] [[Setting]] [[StatePath]] [[ThemaRoot]] [[Themes]] [[Walk]]
