```
// checkName: имя темы или концепта — правило допустимого имени (с прописной, до 64 знаков, без пробелов и разделителей пути) — системный фрейм Prob; ошибка — его текст
func (q *Medium) checkName(name string) error {
v, err := q.core.Invoke("Prob", []format.Value{{Kind: format.String, Text: name}}, q.cenv)
if err != nil {return err}
if v.Kind == format.String {return errors.New(v.Text)}; return nil }
```
[[Invoke]] [[Kind]] [[Medium]] [[Value]]