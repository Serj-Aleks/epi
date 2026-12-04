```
// listBlock: блок имён «[ A B ]»
func listBlock(ns []string) format.Value {
v := format.Value{Kind: format.Array}
for _, n := range ns {v.Items = append(v.Items, format.Value{Kind: format.Term, Text: n})}; return v }
```
[[Kind]] [[Value]]