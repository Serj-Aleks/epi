```
// Split: текст на предикации верхнего уровня в каноническом виде (на каждую — свой ответ)
func Split(text string) ([]string, error) {
vs, err := format.Parse(text)
if err != nil {return nil, err}
var out []string
for _, seg := range segments(vs) {out = append(out, format.Canon(seg))}; return out, nil }
```
[[Canon]] [[Parse]] [[Segments]]