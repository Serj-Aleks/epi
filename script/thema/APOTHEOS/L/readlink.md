```
// readLink: прямой список связи (и синонимов Alias) param в файле концепта path
func readLink(path, param string) []string {
b, err := arca.Read(path)
if err != nil {return nil}
lines, err := conceptLines(b)
if err != nil {return nil}
for _, l := range lines {
	if !disp.IsParam(l) || !format.SameTerm(disp.LineKey(l), param) {continue}
	vs, err := format.Parse(strings.TrimSpace(l[strings.Index(l, ":")+1:]))
	if err != nil || len(vs) == 0 {return nil}; return names(vs[:1])}; return nil }
```
[[ConceptLines]] [[IsParam]] [[LineKey]] [[Names]] [[Parse]] [[Read]] [[SameTerm]]
