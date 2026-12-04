```
// sdictLoad: системные фреймы ../sdict в контекст — модели файла: параметры и тело (LoadFrame), как загрузка тем в infra; копий фреймов в тестах нет
func sdictLoad(t testing.TB, in *disp.Interp, env *disp.Env) {
err := filepath.WalkDir("../sdict", func(p string, d fs.DirEntry, err error) error {
	if err != nil || d.IsDir() || !strings.HasSuffix(p, ".uic") {return err}
	base := strings.TrimSuffix(filepath.Base(p), ".uic")
	r, n := utf8.DecodeRuneInString(base)
	name := strings.ToUpper(string(r)) + base[n:]
	b, err := os.ReadFile(p)
	if err != nil {return err}
	ms, _, err := disp.ReadModels(b)
	if err != nil {return fmt.Errorf("%s: %w", p, err)}
	if err := in.LoadFrame(env, name, ms, nil); err != nil {return fmt.Errorf("%s: %w", p, err)}; return nil})
if err != nil {t.Fatal(err)} }
```
[[Env]] [[Interp]] [[LoadFrame]] [[ReadModels]]
