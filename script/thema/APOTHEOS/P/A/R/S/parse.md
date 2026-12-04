```
// Parse: весь текст — значения верхнего уровня; при ошибке ввод отвергается целиком
func Parse(text string) ([]Value, error) {
p := &parser{src: []rune(text), line: 1, col: 1}
items, err := p.seq(0, 0, 0)
if err != nil {return nil, err}; return items, nil }
```
[[Parser]] [[Seq]] [[Value]]