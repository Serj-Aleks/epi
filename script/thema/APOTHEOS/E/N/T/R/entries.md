```
// Entries: объектный блок на пары «ключ — значение»
func (v Value) Entries() []Entry {
var es []Entry
for i := 0; i < len(v.Items); i++ {
	if isKey(v.Items, i) {
		es = append(es, Entry{Key: v.Items[i]})
		i++} else if len(es) > 0 {es[len(es)-1].Value = append(es[len(es)-1].Value, v.Items[i])}}; return es }
```
[[Entry]] [[IsKey]] [[Value]]
