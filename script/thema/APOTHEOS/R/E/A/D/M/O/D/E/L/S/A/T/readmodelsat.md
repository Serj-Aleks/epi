```
// readModelsAt: модели файла концепта path; нет файла — пусто
func readModelsAt(path string) ([]disp.Model, []string, error) {
b, err := arca.Read(path)
if os.IsNotExist(err) {return nil, nil, nil}
if err != nil {return nil, nil, err}
ms, legacy, err := disp.ReadModels(b)
if err != nil {return nil, nil, fmt.Errorf("%s: %w", path, err)}; return ms, legacy, nil }
```
[[Model]] [[Read]] [[ReadModels]]
