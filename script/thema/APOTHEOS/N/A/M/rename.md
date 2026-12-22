```
// rename: rename [ Старое Новое ] — файлы концепта, спутников и img/<имя>.* под новым именем; в телах активных фреймов темы — новое имя (swapBodies)
// в той же папке, имя заменяется во всех связях и в контенте, контекст темы заново; ответ — новое имя; концепта в теме нет — корень лексикона
func (q *Medium) rename(arg format.Value) (format.Value, bool) {
if q.theme == "" || arg.Kind != format.Array || len(arg.Items) != 2 || arg.Items[0].Kind != format.Term || arg.Items[1].Kind != format.Term {return format.Value{}, false}
src, name := q.cidx[strings.ToLower(arg.Items[0].Text)], format.Capital(arg.Items[1].Text)
if src == "" {return q.renameRoot(arg.Items[0].Text, name)}
if q.checkName(name) != nil {q.in.RawErr = fmt.Errorf("имя %s — с прописной буквы, без пробелов", name); return format.Value{}, false}
if p := q.conceptPath(name); p != "" && !strings.EqualFold(arg.Items[0].Text, name) {q.in.RawErr = fmt.Errorf("концепт %s уже есть", name); return format.Value{}, false}
old := disp.ConceptName(src, "")
dst := filepath.Join(filepath.Dir(src), strings.ToLower(name)+".uic")
if dst != src {
	files := conceptFiles(src, dst)
	for _, f := range files {if arca.Exists(f[1]) {return format.Value{}, false}}
	for _, f := range files {if err := arca.Move(f[0], f[1]); err != nil {return format.Value{}, false}}}
if err := q.gidRename(q.theme, old, name); err != nil {q.in.RawErr = err; return format.Value{}, false}
if err := q.replaceRefs(old, name, false); err != nil {return format.Value{}, false}
if err := q.swapBodies(old, name); err != nil {q.in.RawErr = err; return format.Value{}, false}
q.indexConcepts()
q.env = disp.NewEnv(nil)
if q.loadPrepDefs() != nil || q.loadConcepts() != nil {return format.Value{}, false}; return format.Value{Kind: format.Term, Text: name}, true }
```
[[Capital]] [[Checkname]] [[ConceptFiles]] [[ConceptName]] [[ConceptPath]] [[Exists]] [[GidRename]] [[IndexConcepts]] [[Kind]] [[LoadPrepDefs]] [[LoadConcepts]] [[Medium]] [[Move]] [[NewEnv]] [[Renameroot]] [[Replacerefs]] [[SwapBodies]] [[Value]]
