```
// items: значения блока [ … ] ключа
func items(vs []format.Value) []format.Value {
if len(vs) == 1 && vs[0].Kind == format.Array {return vs[0].Items}; return nil }
```
[[Kind]] [[Value]]