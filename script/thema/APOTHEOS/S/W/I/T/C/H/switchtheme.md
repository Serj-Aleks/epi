```
// switchTheme: тема активна — контекст заново (определения препозиций и концепты темы), база нераспознанных темы, последний открытый сеанс; папки prtcl нет (тема пришла апдейтом, сеансы в репозиторий не идут) — заводится; тема не загрузилась — назад к прежней теме и её сеансу, ответ — ошибка
func (q *Medium) switchTheme(name string) error {
pt, pc := q.theme, q.cur
back := func(err error) error {
	q.theme = ""
	if pt != "" && pt != name && q.switchTheme(pt) == nil && pc != "" && pc != q.cur && arca.Exists(q.seans(pc)) {q.switchTo(pc)}; return err}
q.theme, q.cur, q.closed, q.turns = name, "", false, nil
if err := arca.MkDir(filepath.Join(q.themaDir(), "prtcl")); err != nil {return back(err)}
q.indexConcepts()
q.in.Unknown = nil
if err := q.loadIgnor(); err != nil {return back(err)}
q.env = disp.NewEnv(nil)
if err := q.loadPrepDefs(); err != nil {return back(err)}
if err := q.loadConcepts(); err != nil {return back(err)}
ss, err := q.list()
if err != nil {return err}
for _, s := range ss {if !s.Closed {return q.switchTo(s.Name)}}; q.saveState(); return nil }
```
[[Exists]] [[IndexConcepts]] [[List]] [[LoadPrepDefs]] [[LoadConcepts]] [[LoadIgnor]] [[Medium]] [[MkDir]] [[NewEnv]] [[SaveState]] [[Seans]] [[SwitchTo]] [[ThemaDir]]
