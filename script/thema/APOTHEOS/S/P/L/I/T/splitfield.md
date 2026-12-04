```
// splitField: «Фрейм.Параметр» → фрейм и параметр, оба с прописной; параметр «l-OOT» / «r-OOT» — слот модели по индексу (ModelSlot)
func splitField(t string) (frame, param string, ok bool) {
f, p, ok := strings.Cut(t, ".")
if !ok || strings.Contains(p, ".") || format.IsPrepTerm(f) || format.IsPrepTerm(p) && !slotKey.MatchString(p) {return "", "", false}; return f, p, true }
```
[[IsPrepTerm]] [[SlotKey]]
