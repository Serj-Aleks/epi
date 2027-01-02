```
// open: среда — интерпретатор ядра с системными фреймами sdict (нет Sdir — ошибка запуска), фреймы-интерпретаторы (их препозиции — в sdict, Prepos), транслятор trans, препозиции без вычисления операнда
// (nexus, qwest, qwizt, clone, rename, import, union); фреймы автора — в теме, определения препозиций — общие
// для всех тем (имя интерпретатора — не определение); контекст — определения препозиций и концепты темы
func open(dir string) (*Medium, error) {
q := &Medium{dir: dir}
q.core, q.cenv = disp.New(coreLimit, nil), disp.NewEnv(nil)
q.core.Root = dir
if err := q.loadConceptsIn(q.core, q.cenv, filepath.Join(dir, "sdict")); err != nil {return nil, err}
if err := sdictCheck(q.core, q.cenv); err != nil {return nil, fmt.Errorf("системный фрейм %v в папке sdict — без него ядро не работает; папка sdict приходит с апдейтом, обновите script", err)}
q.in = disp.New(limit, func(string) bool { return false })
q.in.FrameOf("trans").Kernel["trans"] = q.trans
q.in.Root = q.dir
q.in.Raw = map[string]func(format.Value) (format.Value, bool){"nexus": q.nexus, "qwest": q.qwest, "clone": q.clone, "rename": q.rename, "qwizt": q.qwizt, "import": q.importz, "union": q.union, "radix": q.radix, "epic": q.epicz, "vers": q.versz, "retr": q.retrz, "metr": q.metr, "mappa": q.mappaz}
q.in.OnParam = q.writeConcept
q.in.OnFrame = func(name string, body []format.Value) {if err := q.writeBody(name, body); err != nil {log.Print(err)}}
q.in.OnPrepDef = func(name, target string) {
	if q.in.FrameOf(name) != nil {return}
	if err := arca.WriteLines(q.frameFile("preposit", name), []string{name + " : " + target}); err != nil {log.Print(err)}}
q.env = disp.NewEnv(nil)
if err := q.loadPrepDefs(); err != nil {return nil, err}
if err := q.gidInit(); err != nil {return nil, fmt.Errorf("Gid: %w", err)}
if err := q.startTheme(); err != nil {return nil, err}; return q, nil }
```
[[Clone]] [[CoreLimit]] [[Epicz]] [[FrameFile]] [[FrameOf]] [[GidInit]] [[Importz]] [[Limit]] [[LoadPrepDefs]] [[LoadConceptsIn]] [[Mappaz]] [[Medium]] [[Metr]] [[New]] [[NewEnv]] [[Nexus]] [[Qwest]] [[Qwizt]] [[Radix]] [[Rename]] [[Retrz]] [[SdictCheck]] [[StartTheme]] [[Trans]] [[Union]] [[Value]] [[Versz]] [[WriteBody]] [[WriteConcept]] [[WriteLines]]
