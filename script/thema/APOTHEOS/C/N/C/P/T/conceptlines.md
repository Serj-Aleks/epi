```
// ConceptLines: параметры концепта строками «Параметр : значение» (модели вне тела) и строки тела прежней записи
func ConceptLines(b []byte) ([]string, error) {
ms, legacy, err := ReadModels(b)
if err != nil {return nil, err}; return append(ParamLines(ms), legacy...), nil }
```
[[ParamLines]] [[ReadModels]]
