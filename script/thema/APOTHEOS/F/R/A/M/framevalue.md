```
// frameValue: фрейм как значение — объектный блок его параметров
func frameValue(b *binding) format.Value {
var keys []string
if ps := b.params; ps != nil {for k := range ps.idx {if ps.held(k) != nil {keys = append(keys, k)}}}
sort.Strings(keys)
v := format.Value{Kind: format.Object, Items: []format.Value{}}
for _, k := range keys {
	v.Items = append(v.Items, format.Value{Kind: format.Term, Text: k}, format.Value{Kind: format.Op, Text: ":"})
	v.Items = append(v.Items, b.params.held(k).pred...)}; return v }
```
[[Binding]] [[Held]] [[Kind]] [[Value]]
