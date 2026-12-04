```
// one: одно значение ключа
func one(vs []format.Value) (format.Value, error) {
if len(vs) != 1 {return none, fmt.Errorf("снимок: не одно значение: %s", format.Canon(vs))}; return vs[0], nil }
```
[[Canon]] [[None]] [[Value]]
