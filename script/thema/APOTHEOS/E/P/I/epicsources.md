```
// epicSources: файлы кода script по шаблонам epicGlobs, путь от папки script
func epicSources(dir string) []string {
var out []string
for _, g := range epicGlobs {
	ms, _ := filepath.Glob(filepath.Join(dir, filepath.FromSlash(g)))
	for _, m := range ms {r, _ := filepath.Rel(dir, m); out = append(out, filepath.ToSlash(r))}}
return out }
```
[[EpicGlobs]]
