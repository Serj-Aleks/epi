```
// Prep: интерпретатор препозиции; ok=false — для таких аргументов интерпретации нет (в базу нераспознанных)
type Prep func(a, b *format.Value) (format.Value, bool)
```
[[Value]]