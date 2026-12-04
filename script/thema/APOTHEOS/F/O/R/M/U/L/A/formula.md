```
// formula: значение — предикация (живая формула): больше одного значения и не только блоки (списки, связи [ прямые ] [ обратные ])
func formula(vs []format.Value) bool {
if len(vs) < 2 {return false}
for _, v := range vs {if v.Kind != format.Array {return true}}; return false }
```
[[Kind]] [[Value]]
