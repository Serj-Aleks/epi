```
// errosFrame: фрейм erros; ядро — в mistk и fixer (нужен контекст)
func errosFrame() *Frame {
stub := func(a, b *format.Value) (format.Value, bool) {return none, false}
return &Frame{Name: "erros", Kernel: map[string]Prep{"mistk": stub, "fixer": stub}} }
```
[[Frame]] [[None]] [[Prep]] [[Value]]
