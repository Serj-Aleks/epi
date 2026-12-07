```
// loadConceptsIn: концепты в папке root в контекст env интерпретатора in — имя из пути; у связи в контекст — только прямой список; тело — модели по Corpus (LoadFrame)
func (q *Medium) loadConceptsIn(in *disp.Interp, env *disp.Env, root string) error {return arca.Walk(root, func(path string, d os.DirEntry, err error) error {
	if os.IsNotExist(err) && path == root {return nil}
	if err != nil {return err}
	if d.IsDir() && d.Name() == "prtcl" {return filepath.SkipDir}
	if d.IsDir() || !strings.HasSuffix(path, ".uic") {return nil}
	b, err := arca.Read(path)
	if err != nil {return err}
	name := disp.ConceptName(path, root)
	ms, _, err := disp.ReadModels(b)
	if err != nil {return fmt.Errorf("%s: %w", path, err)}
	link := func(k string) bool {_, ok := q.linkRoot(k); return ok}
	if err := in.LoadFrame(env, name, ms, link); err != nil {return fmt.Errorf("%s: %w", path, err)}; return nil}) }
```
[[ConceptName]] [[Env]] [[Interp]] [[LinkRoot]] [[LoadFrame]] [[Medium]] [[Read]] [[ReadModels]] [[Walk]]
