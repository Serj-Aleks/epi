```
// loadIgnor: база нераспознанных темы — системный фрейм Obscura (строка на предикацию, нечитаемое — строкой)
func (q *Medium) loadIgnor() error {
v, err := q.core.Invoke("Obscura", []format.Value{{Kind: format.String, Text: q.theme}}, q.cenv)
if err != nil {return fmt.Errorf("системный фрейм Obscura (база нераспознанных) не ответил: %v", err)}
for _, u := range v.Items {q.in.Unknown = append(q.in.Unknown, u.Text)}; return nil }
```
[[Invoke]] [[Kind]] [[Medium]] [[Value]]