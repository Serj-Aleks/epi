```
// keyed: определение «Ключ : значение» объекта o (ключ — терм или строка, clavis)
func keyed(o *[]format.Value, k string, v ...format.Value) {
*o = append(append(*o, clavis(k), format.Value{Kind: format.Op, Text: ":"}), v...) }
```
[[Clavis]] [[Kind]] [[Value]]