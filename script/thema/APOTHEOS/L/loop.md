```
// loop: выполнять записи выше base, пока не кончатся; ошибка или нераспознанное внутри fixer (caught) — до ближайшей записи fixer выше base,
// она даёт пару с текстом; лимит (Stopped) и всё без fixer — записи снимаются (вызовы фреймов возвращают ячейки), ошибка — вверх
func (in *Interp) loop(base int) (format.Value, error) { return in.loopAt(base, none) }
```
[[Interp]] [[LoopAt]] [[None]] [[Value]]
