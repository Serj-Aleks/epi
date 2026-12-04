```
// strs: список строк
func strs(ss []string) format.Value {
out := format.Value{Kind: format.Array, Items: []format.Value{}}
for _, s := range ss {out.Items = append(out.Items, format.Value{Kind: format.String, Text: s})}; return out }
```
[[Kind]] [[Value]]
