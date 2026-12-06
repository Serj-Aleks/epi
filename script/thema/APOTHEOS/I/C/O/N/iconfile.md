```
// iconFile: картинка концепта — <папка>/<имя>.svg или <папка>/img/<имя>.png|jpg|jpeg|webp|gif|ico; системный фрейм (sys или концепт найден только в sdict) — своя svg или общая sdict/sdict.svg
func (q *Medium) iconFile(name string, sys bool) string {
if name == "" || strings.ContainsAny(name, "/\\") {return ""}
roots := []string{q.themaDir()}
if p := q.pathOf(name, sys); q.inSdict(p) {if s := strings.TrimSuffix(p, ".uic") + ".svg"; arca.Exists(s) {return s}; if s := filepath.Join(q.dir, "sdict", "sdict.svg"); arca.Exists(s) {return s}}
for _, c := range []string{"radix", "preposit"} {roots = append(roots, filepath.Join(q.dir, "lexic", c))}
base := strings.ToLower(name)
for _, r := range roots {
	dir := filepath.Dir(q.letterPath(r, name))
	if r == q.themaDir() {dir = filepath.Dir(q.conceptFile(name))}
	if p := filepath.Join(dir, base+".svg"); arca.Exists(p) {return p}
	for _, ext := range []string{"png", "jpg", "jpeg", "webp", "gif", "ico"} {if p := filepath.Join(dir, "img", base+"."+ext); arca.Exists(p) {return p}}}; return "" }
```
[[ConceptFile]] [[Exists]] [[InSdict]] [[LetterPath]] [[Medium]] [[PathOf]] [[ThemaDir]]