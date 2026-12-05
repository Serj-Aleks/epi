```
// jsCode: текст js без строк и комментариев — их символы заменяются пробелами, переводы строк остаются (номера строк те же); в шаблоне `…${…}…` код подстановки остаётся
func jsCode(text string) string {
b := []rune(text)
blank := func(i int) {if b[i] != '\n' {b[i] = ' '}}
var tpl []int // глубина скобок в подстановках открытых шаблонов
for i := 0; i < len(b); i++ {
	c := b[i]
	switch {
	case c == '/' && i+1 < len(b) && b[i+1] == '/':
		for ; i < len(b) && b[i] != '\n'; i++ {blank(i)}
	case c == '/' && i+1 < len(b) && b[i+1] == '*':
		for ; i < len(b) && !(b[i] == '*' && i+1 < len(b) && b[i+1] == '/'); i++ {blank(i)}
		if i+1 < len(b) {blank(i); i++; blank(i)}
	case c == '"' || c == '\'':
		blank(i)
		for i++; i < len(b) && b[i] != c && b[i] != '\n'; i++ {if b[i] == '\\' && i+1 < len(b) {blank(i); i++}; blank(i)}
		if i < len(b) {blank(i)}
	case c == '`' || (c == '}' && len(tpl) > 0 && tpl[len(tpl)-1] == 0):
		if c == '}' {tpl = tpl[:len(tpl)-1]}
		blank(i)
		for i++; i < len(b) && b[i] != '`' && !(b[i] == '$' && i+1 < len(b) && b[i+1] == '{'); i++ {if b[i] == '\\' && i+1 < len(b) {blank(i); i++}; blank(i)}
		if i < len(b) && b[i] == '$' {blank(i); i++; blank(i); tpl = append(tpl, 0)} else if i < len(b) {blank(i)}
	case c == '{' && len(tpl) > 0: tpl[len(tpl)-1]++
	case c == '}' && len(tpl) > 0: tpl[len(tpl)-1]--}}
return string(b) }
```