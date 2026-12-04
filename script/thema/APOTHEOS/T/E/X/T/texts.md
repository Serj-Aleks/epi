```
// texts: список строк, который системный фрейм name дал на текст
func (q *Medium) texts(name, text string) []string {
v, err := q.core.Invoke(name, []format.Value{{Kind: format.String, Text: text}}, q.cenv)
if err != nil {log.Printf("%s: %v", name, err); return nil}
var out []string
for _, x := range v.Items {out = append(out, x.Text)}; return out }
```
[[Invoke]] [[Kind]] [[Medium]] [[Value]]