```
// pattern: шаблон из строки; ошибка записи — не распознано
func pattern(v *format.Value) (*regexp.Regexp, bool) {
s, ok := text(v)
if !ok {return nil, false}; return compiled(s) }
```
[[Compiled]] [[Text]] [[Value]]