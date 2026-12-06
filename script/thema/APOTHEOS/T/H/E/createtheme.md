```
// createTheme: новая тема с протоколом prtcl
func (q *Medium) createTheme(name string) error {
if err := q.checkName(name); err != nil {return err}
if t, ok := q.themeExists(name); ok {return fmt.Errorf("тема %s уже есть", t)}
if err := arca.MkDir(filepath.Join(q.themaRoot(), name, "prtcl")); err != nil {return err}; return q.switchTheme(name) }
```
[[Checkname]] [[Medium]] [[MkDir]] [[SwitchTheme]] [[ThemaRoot]] [[ThemeExists]]
