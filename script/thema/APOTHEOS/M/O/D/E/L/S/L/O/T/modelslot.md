```
// ModelSlot: ключ «l-OOT» / «r-OOT» — слот модели по индексу: сторона (l, r) и индекс
func ModelSlot(k string) (string, string, bool) {
m := slotKey.FindStringSubmatch(k)
if m == nil {return "", "", false}; return m[1], m[2], true }
```
[[SlotKey]]
