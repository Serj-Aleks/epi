```
// Names: имена из предикации — блок [ A B ] или термы
func Names(vs []Value) []string {
var ns []string
for _, v := range vs {
	if v.Kind == Array {ns = append(ns, Names(v.Items)...)} else if v.Kind == Term {ns = append(ns, v.Text)}}; return ns }
```
[[Kind]] [[Value]]