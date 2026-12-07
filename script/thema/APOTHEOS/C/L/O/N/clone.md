```
// трансформации концептов: clone, rename, import, union — файлы, спутники и связи
// clone: clone [ Исходный Новый ] — файл, спутники и img/<имя>.* под новым именем в папку исходного; у активного фрейма имя исходного в теле и параметрах — новое (swapBody)
// прямые списки — те же, клон — в обратных у их целей (relink); ответ — имя клона
func (q *Medium) clone(arg format.Value) (format.Value, bool) {
if q.theme == "" || arg.Kind != format.Array || len(arg.Items) != 2 || arg.Items[0].Kind != format.Term || arg.Items[1].Kind != format.Term {return format.Value{}, false}
src, name := q.cidx[strings.ToLower(arg.Items[0].Text)], format.Capital(arg.Items[1].Text)
if src == "" {return q.renameRoot(arg.Items[0].Text, name)}
if q.checkName(name) != nil {q.in.RawErr = fmt.Errorf("имя %s — с прописной буквы, без пробелов", name); return format.Value{}, false}
if q.conceptPath(name) != "" {q.in.RawErr = fmt.Errorf("концепт %s уже есть", name); return format.Value{}, false}
dst := filepath.Join(filepath.Dir(src), strings.ToLower(name)+".uic")
files := conceptFiles(src, dst)
for _, f := range files {if arca.Exists(f[1]) {return format.Value{}, false}}
for _, f := range files {if err := arca.CopyFile(f[0], f[1]); err != nil {return format.Value{}, false}}
if err := q.swapBody(dst, arg.Items[0].Text, name); err != nil {q.in.RawErr = err; return format.Value{}, false}
if err := q.gidNew(dst); err != nil {q.in.RawErr = err; return format.Value{}, false}
q.relink(name, dst); return format.Value{Kind: format.Term, Text: name}, true }
```
[[Capital]] [[Checkname]] [[ConceptFiles]] [[ConceptPath]] [[CopyFile]] [[Exists]] [[GidNew]] [[Kind]] [[Medium]] [[Relink]] [[Renameroot]] [[SwapBody]] [[Value]]
