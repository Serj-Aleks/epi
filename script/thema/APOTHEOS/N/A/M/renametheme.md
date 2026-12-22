```
// renameTheme: переименование папки темы; ссылок на имя темы внутри нет; у активной темы — указатель концептов и контекст заново (путь файлов другой, имя может стать или перестать быть системной темой)
func (q *Medium) renameTheme(old, name string) error {
if err := q.checkName(name); err != nil {return err}
cur, ok := q.themeExists(old)
if !ok {return fmt.Errorf("темы %s нет", old)}
if t, ok := q.themeExists(name); ok && t != cur {return fmt.Errorf("тема %s уже есть", t)}
if err := arca.Move(filepath.Join(q.themaRoot(), cur), filepath.Join(q.themaRoot(), name)); err != nil {return err}
if q.theme != cur {return nil}
q.theme = name; q.indexConcepts()
q.env = disp.NewEnv(nil)
if err := q.loadPrepDefs(); err != nil {return err}; return q.loadConcepts() }
```
[[Checkname]] [[IndexConcepts]] [[LoadPrepDefs]] [[LoadConcepts]] [[Medium]] [[Move]] [[NewEnv]] [[ThemaRoot]] [[ThemeExists]]
