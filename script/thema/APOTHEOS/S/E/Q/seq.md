```
// seq: значения до закрывающей скобки end (0 — до конца текста)
func (p *parser) seq(end rune, line, col int) ([]Value, error) {
var items []Value
for {
	for p.pos < len(p.src) && isSpace(p.peek()) {p.next()}
	if p.pos >= len(p.src) {if end != 0 {return nil, p.errAt(line, col, "блок не закрыт: нет «%c»", end)}; return items, nil}
	r := p.peek()
	if r == end && end != 0 {p.next(); return items, nil}
	if strings.ContainsRune("])}", r) {return nil, p.errAt(p.line, p.col, "лишняя закрывающая скобка «%c»", r)}
	v, err := p.parseValue()
	if err != nil {return nil, err}
	v.End = p.line
	items = append(items, v)} }
```
[[Errat]] [[Isspace]] [[Next]] [[Parser]] [[Parsevalue]] [[Peek]] [[Value]]