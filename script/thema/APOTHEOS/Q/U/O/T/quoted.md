```
// quoted: содержимое строки в кавычках
func (p *parser) quoted(line, col int) (string, error) {
var b strings.Builder
for {
	if p.pos >= len(p.src) {return "", p.errAt(line, col, "строка не закрыта: нет «\"»")}
	r := p.next()
	switch r {
	case '"':
		_, err := p.after(Value{}); return b.String(), err
	case '\n': return "", p.errAt(line, col, "перевод строки внутри «\"…\"»: для многострочного текста — ''…''")
	case '\\':
		if p.pos >= len(p.src) {return "", p.errAt(line, col, "строка не закрыта: нет «\"»")}
		l, c := p.line, p.col
		e := p.next()
		m := map[rune]rune{'"': '"', '\\': '\\', 'n': '\n', 't': '\t'}
		x, ok := m[e]
		if !ok {return "", p.errAt(l, c-1, "неизвестное экранирование «\\%c»", e)}
		b.WriteRune(x)
	default:
		b.WriteRune(r)}} }
```
[[After]] [[Errat]] [[Next]] [[Parser]] [[Value]]