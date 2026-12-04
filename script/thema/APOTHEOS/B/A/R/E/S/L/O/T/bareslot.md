```
// BareSlot: список из двух и больше имён — в слот без скобок (обратное listSlot)
func BareSlot(r string) string {
vs, err := format.Parse(r)
if err != nil || len(vs) != 1 || vs[0].Kind != format.Array || len(vs[0].Items) < 2 {return r}
for _, v := range vs[0].Items {if v.Kind != format.Term {return r}}; return format.Canon(vs[0].Items) }
```
[[Canon]] [[Kind]] [[Parse]]
