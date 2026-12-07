```
// iconOther: картинка концепта другой темы — <папка концепта>/<имя>.svg или img/<имя>.*
func (q *Medium) iconOther(theme, name string) string {
if _, ok := q.themeExists(theme); !ok || strings.ContainsAny(name, "/\\") {return ""}
p := arca.ThemeIndex(filepath.Join(q.themaRoot(), theme))[strings.ToLower(name)]
if p == "" {return ""}
base := strings.TrimSuffix(p, ".uic")
if arca.Exists(base + ".svg") {return base + ".svg"}
for _, e := range []string{"png", "jpg", "jpeg", "webp", "gif", "ico"} {if f := filepath.Join(filepath.Dir(p), "img", filepath.Base(base)+"."+e); arca.Exists(f) {return f}}; return "" }
```
[[Exists]] [[Medium]] [[Themaroot]] [[Themeexists]] [[Themeindex]]