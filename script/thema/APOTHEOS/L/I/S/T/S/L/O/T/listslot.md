```
// listSlot: слот (текст r, разобранный vs) из нескольких имён без препозиции — список [ … ]
func listSlot(r string, vs []format.Value) string {
if parsel(vs) {return "[ " + r + " ]"}; return r }
```
[[Parsel]] [[Value]]
