```
// exOf: значение Ex фрейма (модели ms); нет — пусто
func exOf(ms []disp.Model) string {
for _, m := range ms {if format.SameTerm(m.L, "Ex") {return m.R}}; return "" }
```
[[Model]] [[SameTerm]]
