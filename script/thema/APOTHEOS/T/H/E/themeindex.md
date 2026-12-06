```
// themeIndex: указатель концептов темы в папке dir — имя (строчными) → файл
func themeIndex(dir string) map[string]string {
idx := map[string]string{}
arca.Walk(dir, func(path string, d os.DirEntry, err error) error {
	if err != nil {return nil}
	if d.IsDir() && d.Name() == "prtcl" {return filepath.SkipDir}
	if !d.IsDir() && strings.HasSuffix(path, ".uic") {idx[strings.ToLower(strings.TrimSuffix(d.Name(), ".uic"))] = path}; return nil}); return idx }
```
[[Walk]]
