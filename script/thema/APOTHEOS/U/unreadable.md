```
// Unreadable: текст не прочитан — тоже предикация без обработчика: вопрос «записать?» и запись в базу
func (in *Interp) Unreadable(text string, err error) {
if in.Ask != nil && in.Ask(fmt.Sprintf("предикация «%s» не прочитана: %v. Записать её?", text, err)) {in.Unknown = append(in.Unknown, text)} }
```
[[Interp]]