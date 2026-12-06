```
// themeIcon: картинка темы — <тема>/<Тема>.svg или <тема>/img/<Тема>.png|…
func (q *Medium) themeIcon(name string) string {
dir := filepath.Join(q.themaRoot(), name)
for _, n := range []string{name, strings.ToLower(name)} {
	if p := filepath.Join(dir, n+".svg"); arca.Exists(p) {return p}
	for _, e := range []string{"png", "jpg", "jpeg", "webp", "gif", "ico"} {if p := filepath.Join(dir, "img", n+"."+e); arca.Exists(p) {return p}}}; return "" }
```
[[Exists]] [[Medium]] [[Themaroot]]