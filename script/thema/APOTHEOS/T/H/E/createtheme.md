```
// createTheme: новая тема с протоколом prtcl
func (q *Medium) createTheme(name string) error {
if err := q.checkName(name); err != nil {return err}
if t, ok := q.themeExists(name); ok {return fmt.Errorf("тема %s уже есть", t)}
if err := os.MkdirAll(filepath.Join(q.themaRoot(), name, "prtcl"), 0755); err != nil {return err}; return q.switchTheme(name) }
```
[[CheckName]] [[Medium]] [[SwitchTheme]] [[ThemaRoot]] [[ThemeExists]]