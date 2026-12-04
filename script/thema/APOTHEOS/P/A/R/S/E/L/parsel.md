```
// parsel: два и больше имени без препозиции — список
func parsel(vs []format.Value) bool {
if len(vs) < 2 {return false}
for _, v := range vs {if v.Kind != format.Term {return false}}; return true }
```
[[Kind]] [[Value]]
