```
// obj: модель «класс { … }» (индекс — после обхода)
func (w *snapper) obj(kind string, o []format.Value) Model {
return Model{L: kind, R: format.Canon([]format.Value{{Kind: format.Object, Items: o}})} }
```
[[Canon]] [[Kind]] [[Model]] [[Snapper]] [[Value]]