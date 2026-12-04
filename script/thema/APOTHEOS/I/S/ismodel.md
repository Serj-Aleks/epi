```
// isModel: токен модели ->
func isModel(v format.Value) bool { return v.Kind == format.Op && v.Text == "->" }
```
[[Kind]] [[Value]]