```
// setting: значение настройки концепта (Nord : Links) без кавычек
func setting(path, key string) string {
b, err := os.ReadFile(path)
if err != nil {return ""}
lines, _ := conceptLines(b)
for _, l := range lines {
	if !disp.IsParam(l) || !format.SameTerm(disp.LineKey(l), key) {continue}
	vs, err := format.Parse(strings.TrimSpace(l[strings.Index(l, ":")+1:]))
	if err == nil && len(vs) == 1 {return vs[0].Text}}; return "" }
```
[[Conceptlines]] [[Isparam]] [[Linekey]] [[Parse]] [[Sameterm]]
