```
// sdictUpdate: sdict из репозитория — архив ветки, из него только script/sdict во временную папку; проверка: загрузка и Sdir;
// не прошла — sdict прежний, ошибка; прошла — папка заменяется целиком, контекст ядра и темы заново; ответ — число фреймов
func (q *Medium) sdictUpdate() (int, error) {
resp, err := http.Get(sdictSource)
if err != nil {return 0, fmt.Errorf("репозиторий недоступен: %v — проверьте сеть", err)}
defer resp.Body.Close()
if resp.StatusCode != http.StatusOK {return 0, fmt.Errorf("репозиторий ответил %s", resp.Status)}
gz, err := gzip.NewReader(resp.Body)
if err != nil {return 0, fmt.Errorf("архив не читается: %v", err)}
dir, tmp := filepath.Join(q.dir, "sdict"), filepath.Join(q.dir, "sdict.new")
os.RemoveAll(tmp)
defer os.RemoveAll(tmp)
tr, n := tar.NewReader(gz), 0
for {
	h, err := tr.Next()
	if err == io.EOF {break}
	if err != nil {return 0, fmt.Errorf("архив не читается: %v", err)}
	_, rel, _ := strings.Cut(h.Name, "/")
	rel, ok := strings.CutPrefix(rel, "script/sdict/")
	if !ok || h.Typeflag != tar.TypeReg || rel == "" || strings.Contains(rel, "..") {continue}
	dst := filepath.Join(tmp, filepath.FromSlash(rel))
	if err := os.MkdirAll(filepath.Dir(dst), 0755); err != nil {return 0, err}
	b, err := io.ReadAll(tr)
	if err != nil {return 0, err}
	if err := os.WriteFile(dst, b, 0644); err != nil {return 0, err}
	if strings.HasSuffix(rel, ".uic") {n++}}
if n == 0 {return 0, fmt.Errorf("в репозитории нет фреймов sdict — sdict не изменён")}
core, cenv := disp.New(coreLimit, nil), disp.NewEnv(nil)
core.Root = q.dir
if err := q.loadConceptsIn(core, cenv, tmp); err != nil {return 0, fmt.Errorf("новый sdict не загрузился: %v — sdict не изменён", err)}
if err := sdictCheck(core, cenv); err != nil {return 0, fmt.Errorf("в новом sdict не работает %v — sdict не изменён", err)}
old := filepath.Join(q.dir, "sdict.old")
os.RemoveAll(old)
if err := os.Rename(dir, old); err != nil && !os.IsNotExist(err) {return 0, err}
if err := os.Rename(tmp, dir); err != nil {os.Rename(old, dir); return 0, err}
os.RemoveAll(old)
q.core, q.cenv, q.env, q.lords = core, cenv, disp.NewEnv(nil), nil
if err := q.loadAliases(); err != nil {return n, err}
if q.theme != "" {if err := q.loadConcepts(); err != nil {return n, err}}; return n, nil }
```
[[CoreLimit]] [[LoadAliases]] [[LoadConcepts]] [[LoadConceptsIn]] [[Medium]] [[New]] [[NewEnv]] [[SdictCheck]] [[SdictSource]]
