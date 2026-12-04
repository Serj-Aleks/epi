```
// writeModels: модели в файл концепта path (индексы — indexModels)
func (q *Medium) writeModels(path string, ms []disp.Model, legacy []string) error {
if err := q.indexModels(ms); err != nil {return err}; return writeLines(path, disp.ModelsText(ms, legacy)) }
```
[[IndexModels]] [[Medium]] [[Model]] [[ModelsText]] [[WriteLines]]
