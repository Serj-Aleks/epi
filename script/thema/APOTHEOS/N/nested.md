```
// nested: вложенный объект ключа — его определения
func nested(vs []format.Value) map[string][]format.Value {
if len(vs) != 1 || vs[0].Kind != format.Object {return nil}
o := map[string][]format.Value{}
for _, e := range vs[0].Entries() {o[e.Key.Text] = e.Value}; return o }
```
[[Entries]] [[Kind]] [[Value]]