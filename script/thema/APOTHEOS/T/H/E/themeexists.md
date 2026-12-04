```
// themeExists: имя занято (без учёта регистра)
func (q *Medium) themeExists(name string) (string, bool) {
ts, _ := q.themes()
for _, t := range ts {if format.SameTerm(t, name) {return t, true}}; return "", false }
```
[[Medium]] [[Sameterm]] [[Themes]]