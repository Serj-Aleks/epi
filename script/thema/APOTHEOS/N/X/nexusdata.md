```
// nexusData: синонимы и связи концепта name (прямой и обратный списки) по файлам темы и лексикона; найден ли концепт
func (q *Medium) nexusData(name string) ([]string, map[string][2][]string, bool) {
paths := []string{q.conceptFile(name), q.letterPath(filepath.Join(q.dir, "lexic", "radix"), name)}
found := false
for _, p := range paths {if arca.Exists(p) {found = true}}
var alias []string
for _, p := range paths {pa := disp.ReadLink(p, "Alias"); alias = append(alias, pa...)}
links := map[string][2][]string{}
for _, l := range linkOrder {
	var d, i []string
	for _, p := range paths {d = append(d, disp.ReadLink(p, l)...)}
	if found {i = q.invOf(l, name)}
	if len(d)+len(i) > 0 {links[l] = [2][]string{d, i}}}; return alias, links, found }
```
[[ConceptFile]] [[Exists]] [[InvOf]] [[LetterPath]] [[LinkOrder]] [[Medium]] [[ReadLink]]