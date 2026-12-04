```
// errAt: ошибка в строке line, позиции col
func (p *parser) errAt(line, col int, f string, a ...any) error {return &Error{line, col, fmt.Sprintf(f, a...)} }
```
[[Error]] [[Parser]]