```
// loadConceptsIn: концепты в папке root в контекст env интерпретатора in — имя из пути; у связи в контекст — только прямой список; тело — модели по Corpus (LoadFrame); концепт темы без Gid — номер (gidGive)
func (q *Medium) loadConceptsIn(in *disp.Interp, env *disp.Env, root string) error {
hist := map[string][2]map[string]string{}
return arca.Walk(root, func(path string, d os.DirEntry, err error) error {
	if os.IsNotExist(err) && path == root {return nil}
	if err != nil {return err}
	if d.IsDir() && d.Name() == "prtcl" {return filepath.SkipDir}
	if d.IsDir() || !strings.HasSuffix(path, ".uic") {return nil}
	b, err := arca.Read(path)
	if err != nil {return err}
	name := disp.ConceptName(path, root)
	ms, _, err := disp.ReadModels(b)
	if err != nil {return fmt.Errorf("%s: %w", path, err)}
	gid, rel := false, ""
	for _, m := range ms {if format.SameTerm(m.L, gidName) {gid = true}}
	if r, err := filepath.Rel(q.themaRoot(), path); err == nil && !strings.HasPrefix(r, "..") {rel = filepath.ToSlash(r)}
	if t, _, ok := strings.Cut(rel, "/"); ok && !gid {
		if err := q.gidGive(path, t, hist); err != nil {return err}
		if b, err = arca.Read(path); err != nil {return err}
		if ms, _, err = disp.ReadModels(b); err != nil {return fmt.Errorf("%s: %w", path, err)}}
	link := func(k string) bool {_, ok := q.linkRoot(k); return ok}
	if err := in.LoadFrame(env, name, ms, link); err != nil {return fmt.Errorf("%s: %w", path, err)}; return nil}) }
```
[[ConceptName]] [[Env]] [[GidGive]] [[GidName]] [[Interp]] [[LinkRoot]] [[LoadFrame]] [[Medium]] [[Read]] [[ReadModels]] [[SameTerm]] [[ThemaRoot]] [[Walk]]
