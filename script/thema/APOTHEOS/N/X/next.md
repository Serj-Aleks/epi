```
// next: следующая литера со сдвигом, счёт строк и позиций
func (p *parser) next() rune {
r := p.src[p.pos]
p.pos++
if r == '\n' {p.line, p.col = p.line+1, 1} else {p.col++}; return r }
```
[[Parser]]