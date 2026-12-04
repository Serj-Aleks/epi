```
// strList: список строк значением
func strList(ss []string) format.Value {
v := format.Value{Kind: format.Array, Items: []format.Value{}}
for _, s := range ss {v.Items = append(v.Items, format.Value{Kind: format.String, Text: s})}; return v }
```
[[Kind]] [[Value]]