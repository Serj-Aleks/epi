```
// bodyLines: тело концепта path предикациями для интерпретатора — модели по Corpus (BodyPreds); тела нет — пусто
func bodyLines(path string, frame string) ([]string, error) {
ms, _, err := readModelsAt(path)
if err != nil {return nil, err}; return disp.BodyPreds(frame, ms) }
```
[[BodyPreds]] [[ReadModelsAt]]
