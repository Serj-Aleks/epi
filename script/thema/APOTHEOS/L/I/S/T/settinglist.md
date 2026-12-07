```
// settingList: имена в настройке-блоке концепта (Graph : [ nr ], List : [ Taxon ]); одно значение строкой — тоже (Graph : "nr")
func settingList(path, key string) []string {
b, err := arca.Read(path)
if err != nil {return nil}
lines, _ := disp.ConceptLines(b)
for _, l := range lines {
	if !disp.IsParam(l) || !format.SameTerm(disp.LineKey(l), key) {continue}
	vs, err := format.Parse(strings.TrimSpace(l[strings.Index(l, ":")+1:]))
	if err != nil {continue}
	if len(vs) == 1 && vs[0].Kind == format.String {return []string{vs[0].Text}}
	return format.Names(vs)}; return nil }
```
[[ConceptLines]] [[IsParam]] [[Kind]] [[LineKey]] [[Names]] [[Parse]] [[Read]] [[SameTerm]]
