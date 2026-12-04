```
// after: за строкой или тегом нет слитного продолжения
func (p *parser) after(v Value) (Value, error) {
if p.pos < len(p.src) && !isDelim(p.peek()) {return Value{}, p.errAt(p.line, p.col, "после значения нужен пробел или скобка")}; return v, nil }
```
[[Errat]] [[Isdelim]] [[Parser]] [[Peek]] [[Value]]