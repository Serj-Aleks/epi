```
// Error: ошибка разбора с местом
func (e *Error) Error() string {return fmt.Sprintf("строка %d, позиция %d: %s", e.Line, e.Col, e.Msg) }
```
[[Error]]