```
// parseValue: одно значение — блок, строка, тег или атом; определение пишется через пробел «Ключ :»
func (p *parser) parseValue() (Value, error) {
line, col := p.line, p.col
r := p.peek()
switch r {
case '[', '(', '{':
	k := map[rune]Kind{'[': Array, '(': Expr, '{': Object}[r]
	p.next()
	items, err := p.seq(closing(k), line, col)
	if err != nil {return Value{}, err}
	if k == Object {if err := checkObject(items, line, col); err != nil {return Value{}, err}}
	if items == nil {items = []Value{}}; return Value{Kind: k, Items: items, Line: line, Col: col}, nil
case '"':
	p.next()
	s, err := p.quoted(line, col); return Value{Kind: String, Text: s, Line: line, Col: col}, err}
rest := string(p.src[p.pos:min(p.pos+3, len(p.src))])
switch {
case strings.HasPrefix(rest, "''"):
	p.next()
	p.next()
	start := p.pos
	for {
		if p.pos+1 >= len(p.src) {return Value{}, p.errAt(line, col, "длинная строка не закрыта: нет «''»")}
		if p.src[p.pos] == '\'' && p.src[p.pos+1] == '\'' {
			s := string(p.src[start:p.pos])
			p.next()
			p.next(); return p.after(Value{Kind: LongString, Text: s, Line: line, Col: col})}
		p.next()}
case strings.HasPrefix(rest, `##"`), strings.HasPrefix(rest, `#"`):
	k := Binary16
	if rest[1] == '#' {
		k = Binary64
		p.next()}
	p.next()
	p.next()
	s, err := p.quoted(line, col)
	if err != nil {return Value{}, err}
	ok := regexp.MustCompile(`^[0-9A-Fa-f]*$`).MatchString(s)
	if k == Binary64 {ok = regexp.MustCompile(`^[A-Za-z0-9+/=]*$`).MatchString(s)}
	if !ok {return Value{}, p.errAt(line, col, "недопустимые символы в двоичном значении %q", s)}; return Value{Kind: k, Text: s, Line: line, Col: col}, nil
case r == '<' && p.pos+1 < len(p.src) && (unicode.IsLetter(p.src[p.pos+1]) || p.src[p.pos+1] == '/'):
	start := p.pos
	for p.pos < len(p.src) && p.peek() != '>' {
		if p.peek() == '\n' {return Value{}, p.errAt(line, col, "тег не закрыт: нет «>»")}
		p.next()}
	if p.pos >= len(p.src) {return Value{}, p.errAt(line, col, "тег не закрыт: нет «>»")}
	p.next(); return p.after(Value{Kind: Tag, Text: string(p.src[start+1 : p.pos-1]), Line: line, Col: col})}
start := p.pos
for p.pos < len(p.src) && !isDelim(p.peek()) {
	if p.peek() == '"' {return Value{}, p.errAt(p.line, p.col, "кавычка внутри токена")}
	p.next()}
tok := string(p.src[start:p.pos])
if Operators[tok] {return Value{Kind: Op, Text: tok, Line: line, Col: col}, nil}
if len(tok) > 1 && strings.HasSuffix(tok, ":") {return Value{}, p.errAt(line, col, "определение пишется через пробел: «%s :»", strings.TrimSuffix(tok, ":"))}
for _, a := range atoms {if a.re.MatchString(tok) {return Value{Kind: a.kind, Text: tok, Line: line, Col: col}, nil}}; return Value{}, p.errAt(line, col, "непонятный токен %q", tok) }
```
[[After]] [[Atoms]] [[Checkobject]] [[Closing]] [[Errat]] [[Isdelim]] [[Kind]] [[Next]] [[Operators]] [[Parser]] [[Peek]] [[Quoted]] [[Seq]] [[Value]]