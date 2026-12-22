```
// renameRoot: корень lexic/radix old → name: файл по буквам нового имени, имя заменяется в связях и контенте всех тем; ответ — новое имя
func (q *Medium) renameRoot(old, name string) (format.Value, bool) {
rad := filepath.Join(q.dir, "lexic", "radix")
src := q.letterPath(rad, old)
if !arca.Exists(src) {q.in.RawErr = fmt.Errorf("концепта %s в теме нет, корня в лексиконе нет", old); return format.Value{}, false}
if q.checkName(name) != nil {q.in.RawErr = fmt.Errorf("имя %s — с прописной буквы, без пробелов", name); return format.Value{}, false}
dst := q.letterPath(rad, name)
if arca.Exists(dst) && !strings.EqualFold(old, name) {q.in.RawErr = fmt.Errorf("корень %s уже есть", name); return format.Value{}, false}
old = disp.ConceptName(src, "")
if dst != src {
	if err := arca.MkDir(filepath.Dir(dst)); err != nil {return format.Value{}, false}
	for _, f := range conceptFiles(src, dst) {if err := arca.Move(f[0], f[1]); err != nil {return format.Value{}, false}}
	for d := filepath.Dir(src); d != rad && arca.Remove(d) == nil; d = filepath.Dir(d) {}}
if err := q.replaceRefs(old, name, true); err != nil {return format.Value{}, false}
q.indexConcepts()
q.env = disp.NewEnv(nil)
if q.loadPrepDefs() != nil || q.loadConcepts() != nil {return format.Value{}, false}; return format.Value{Kind: format.Term, Text: name}, true }
```
[[Checkname]] [[ConceptFiles]] [[ConceptName]] [[Exists]] [[IndexConcepts]] [[Kind]] [[LetterPath]] [[LoadPrepDefs]] [[LoadConcepts]] [[Medium]] [[MkDir]] [[Move]] [[NewEnv]] [[Remove]] [[Replacerefs]] [[Value]]
