```
// dedupe: строка параметра — без повторов имён в каждом блоке (после замены имени, union)
func dedupe(l string) string {
k := strings.Index(l, ":")
vs, err := format.Parse(strings.TrimSpace(l[k+1:]))
if err != nil {return l}
for i, v := range vs {
	if v.Kind != format.Array {continue}
	var items []format.Value
	for _, x := range v.Items {
		dup := false
		for _, y := range items {if x.Kind == format.Term && y.Kind == format.Term && format.SameTerm(x.Text, y.Text) {dup = true}}
		if !dup {items = append(items, x)}}
	vs[i].Items = items}; return disp.LineKey(l) + " : " + format.Canon(vs) }
```
[[Canon]] [[Kind]] [[Linekey]] [[Parse]] [[Sameterm]] [[Value]]
