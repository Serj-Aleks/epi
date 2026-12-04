```
// ModelsText: модели строками «l-<g> …» / «r-<g> …», затем тело прежней записи
func ModelsText(ms []Model, legacy []string) []string {
var out []string
for _, m := range ms {out = append(out, strings.TrimRight("l-"+m.G+" "+m.L, " "), strings.TrimRight("r-"+m.G+" "+m.R, " "))}; return append(out, legacy...) }
```
[[Model]]
