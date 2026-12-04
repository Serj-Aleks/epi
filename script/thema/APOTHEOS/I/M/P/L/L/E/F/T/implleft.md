```
// implLeft: левый слот импликации «A -> B» — до «->» вне скобок и строк; ok — строка импликация
func implLeft(l string) (string, bool) {
depth, str := 0, false
for i := 0; i < len(l); i++ {
	switch c := l[i]; {
	case c == '"': str = !str
	case str:
	case c == '(' || c == '[' || c == '{': depth++
	case c == ')' || c == ']' || c == '}': depth--
	case depth == 0 && strings.HasPrefix(l[i:], " -> "): return strings.TrimSpace(l[:i]), true}}; return "", false }
```