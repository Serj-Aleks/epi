```
// ReadLink: прямой список связи (и синонимов Alias) param в файле концепта path
func ReadLink(path, param string) []string {
b, err := arca.Read(path)
if err != nil {return nil}
lines, err := ConceptLines(b)
if err != nil {return nil}
for _, l := range lines {
	if !IsParam(l) || !format.SameTerm(LineKey(l), param) {continue}
	vs, err := format.Parse(strings.TrimSpace(l[strings.Index(l, ":")+1:]))
	if err != nil || len(vs) == 0 {return nil}; return format.Names(vs[:1])}; return nil }
```
[[ConceptLines]] [[IsParam]] [[LineKey]] [[Names]] [[Parse]] [[Read]] [[SameTerm]]
