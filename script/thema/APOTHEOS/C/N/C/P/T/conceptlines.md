```
// conceptLines: параметры концепта строками «Параметр : значение» (модели вне тела, dmodl.go) и строки тела прежней записи
func conceptLines(b []byte) ([]string, error) {
ms, legacy, err := disp.ReadModels(b)
if err != nil {return nil, err}; return append(disp.ParamLines(ms), legacy...), nil }
```
[[ParamLines]] [[ReadModels]]
