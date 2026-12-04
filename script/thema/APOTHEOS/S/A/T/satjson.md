```
// satJson: json-спутник концепта path — путь от папки данных, как пишут системные фреймы (scrin)
func (q *Medium) satJson(path string) string {
rel, err := filepath.Rel(q.dir, strings.TrimSuffix(path, ".uic")+".json")
if err != nil {return ""}; return filepath.ToSlash(rel) }
```
[[Medium]]
