```
// termNames: имена (термы) значений, вглубь блоков
func termNames(vs []format.Value) []string {
var ns []string
for _, v := range vs {if v.Kind == format.Array {ns = append(ns, termNames(v.Items)...)} else if v.Kind == format.Term {ns = append(ns, v.Text)}}; return ns }
```
[[Kind]] [[Value]]
