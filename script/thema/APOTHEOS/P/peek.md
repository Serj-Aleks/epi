```
// peek: следующая литера без сдвига
func (p *parser) peek() rune {
if p.pos < len(p.src) {return p.src[p.pos]}; return 0 }
```
[[Parser]]