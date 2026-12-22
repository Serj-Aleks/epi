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
arca.RemoveAll(tmp)
defer arca.RemoveAll(tmp)
tr, n := tar.NewReader(gz), 0
for {
	h, err := tr.Next()
	if err == io.EOF {break}
	if err != nil {return 0, fmt.Errorf("архив не читается: %v", err)}
	_, rel, _ := strings.Cut(h.Name, "/")
	rel, ok := strings.CutPrefix(rel, "script/sdict/")
	if !ok || h.Typeflag != tar.TypeReg || rel == "" || strings.Contains(rel, "..") {continue}
	dst := filepath.Join(tmp, filepath.FromSlash(rel))
	if err := arca.MkDir(filepath.Dir(dst)); err != nil {return 0, err}
	b, err := io.ReadAll(tr)
	if err != nil {return 0, err}
	if err := arca.Write(dst, b); err != nil {return 0, err}
	if strings.HasSuffix(rel, ".uic") {n++}}
if n == 0 {return 0, fmt.Errorf("в репозитории нет фреймов sdict — sdict не изменён")}
core, cenv := disp.New(coreLimit, nil), disp.NewEnv(nil)
core.Root = q.dir
if err := q.loadConceptsIn(core, cenv, tmp); err != nil {return 0, fmt.Errorf("новый sdict не загрузился: %v — sdict не изменён", err)}
if err := sdictCheck(core, cenv); err != nil {return 0, fmt.Errorf("в новом sdict не работает %v — sdict не изменён", err)}
old := filepath.Join(q.dir, "sdict.old")
arca.RemoveAll(old)
if err := arca.Move(dir, old); err != nil && !os.IsNotExist(err) {return 0, err}
if err := arca.Move(tmp, dir); err != nil {arca.Move(old, dir); return 0, err}
arca.RemoveAll(old)
q.core, q.cenv, q.env, q.lords = core, cenv, disp.NewEnv(nil), nil
if err := q.loadPrepDefs(); err != nil {return n, err}
if q.theme != "" {if err := q.loadConcepts(); err != nil {return n, err}}; return n, nil }
```
[[CoreLimit]] [[LoadPrepDefs]] [[LoadConcepts]] [[LoadConceptsIn]] [[Medium]] [[MkDir]] [[Move]] [[New]] [[NewEnv]] [[RemoveAll]] [[SdictCheck]] [[SdictSource]] [[Write]]
