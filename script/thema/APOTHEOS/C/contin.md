```
// Contin: продолжить восстановленную машину — сначала вопрос, который задавался, затем записи; ответ — значение строки
func (in *Interp) Contin() (format.Value, error) {
acc := in.resume
in.resume = none
return in.loopAt(0, acc) }
```
[[Interp]] [[LoopAt]] [[None]] [[Value]]
