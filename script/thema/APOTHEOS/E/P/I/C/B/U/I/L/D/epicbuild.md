```
// EpicBuild: собранные из темы файлы r.Changed — в копию кода script dir (go.mod, arca, format, disp, epic, infra, proba, sdict), там go vet ./... и тесты format, disp, proba (кроме TestEpic: темы в копии нет);
// прошло — файлы в script заменяются, ответ — записанные файлы и true; нет — ошибки по концептам («Концепт, строка N: …»), script не меняется
func EpicBuild(dir string, r EpicRes) ([]string, bool) {
gobin, err := exec.LookPath("go")
if err != nil {return []string{"сборка: нет go"}, false}
tmp, err := os.MkdirTemp("", "epic-")
if err != nil {return []string{"сборка: " + err.Error()}, false}
defer os.RemoveAll(tmp)
for _, d := range []string{"go.mod", "arca", "format", "disp", "epic", "infra", "proba", "sdict"} {
	if err := copyTree(filepath.Join(dir, d), filepath.Join(tmp, d)); err != nil {return []string{"сборка: " + err.Error()}, false}}
for _, rel := range r.Changed {
	if err := os.MkdirAll(filepath.Dir(filepath.Join(tmp, rel)), 0755); err != nil {return []string{"сборка: " + err.Error()}, false}
	if err := os.WriteFile(filepath.Join(tmp, rel), []byte(r.Files[rel]), 0644); err != nil {return []string{"сборка: " + err.Error()}, false}}
for _, args := range [][]string{{"vet", "./..."}, {"test", "-skip", "TestEpic", "./format/...", "./disp/...", "./proba/..."}} {
	cmd := exec.Command(gobin, args...)
	cmd.Dir = tmp
	if b, err := cmd.CombinedOutput(); err != nil {return epicErrs("go "+args[0], string(b), r.Segs), false}}
var out []string
for _, rel := range r.Changed {
	p := filepath.Join(dir, rel)
	if err := os.MkdirAll(filepath.Dir(p), 0755); err == nil {err = os.WriteFile(p+".tmp", []byte(r.Files[rel]), 0644); if err == nil {err = os.Rename(p+".tmp", p)}
		if err == nil {out = append(out, rel+": записан"); continue}}
	out = append(out, rel+": не записан — "+err.Error())}
return out, true }
```
[[CopyTree]] [[EpicErrs]] [[EpicRes]]
