```
// unknown: нераспознанная предикация — вопрос «записать?» (отложен до границы записи — askAt) и запись в базу; внутри fixer — ошибка в паре fixer, без вопроса
func (in *Interp) unknown(toks []format.Value, why string) {
text := format.Canon(toks)
if in.caveo > 0 {panic(caught{fmt.Sprintf("предикация «%s» %s", text, why)})}
if in.Ask != nil {in.pends = append(in.pends, pend{Q: fmt.Sprintf("предикация «%s» %s. Записать её?", text, why), Text: text, lvl: in.nest})} }
```
[[Canon]] [[Caught]] [[Interp]] [[Pend]] [[Value]]