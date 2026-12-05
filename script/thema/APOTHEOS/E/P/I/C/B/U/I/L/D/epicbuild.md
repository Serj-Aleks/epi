```
// epicBuild: собранные из темы файлы r.changed — в копию кода script (go.mod, format, disp, infra, proba, sdict), там go vet ./... и тесты format, disp, proba;
// прошло — файлы в script заменяются, ответ — записанные файлы и true; нет — ошибки по концептам («Концепт, строка N: …», они же — в карточках: epicErr), script не меняется
func (q *Medium) epicBuild(r epicRes) ([]string, bool) {
gobin, err := exec.LookPath("go")
if err != nil {return []string{"сборка: нет go"}, false}
tmp, err := os.MkdirTemp("", "epic-")
if err != nil {return []string{"сборка: " + err.Error()}, false}
defer os.RemoveAll(tmp)
for _, d := range []string{"go.mod", "format", "disp", "infra", "proba", "sdict"} {
	if err := copyTree(filepath.Join(q.dir, d), filepath.Join(tmp, d)); err != nil {return []string{"сборка: " + err.Error()}, false}}
for _, rel := range r.changed {
	if err := os.MkdirAll(filepath.Dir(filepath.Join(tmp, rel)), 0755); err != nil {return []string{"сборка: " + err.Error()}, false}
	if err := os.WriteFile(filepath.Join(tmp, rel), []byte(r.files[rel]), 0644); err != nil {return []string{"сборка: " + err.Error()}, false}}
for _, args := range [][]string{{"vet", "./..."}, {"test", "./format/...", "./disp/...", "./proba/..."}} {
	cmd := exec.Command(gobin, args...)
	cmd.Dir = tmp
	if b, err := cmd.CombinedOutput(); err != nil {out, by := epicErrs("go "+args[0], string(b), r.segs); q.epicErr = by; return out, false}}
var out []string
for _, rel := range r.changed {
	p := filepath.Join(q.dir, rel)
	if err := os.MkdirAll(filepath.Dir(p), 0755); err == nil {err = os.WriteFile(p+".tmp", []byte(r.files[rel]), 0644); if err == nil {err = os.Rename(p+".tmp", p)}
		if err == nil {out = append(out, rel+": записан"); continue}}
	out = append(out, rel+": не записан — "+err.Error())}
return out, true }
```
[[CopyTree]] [[EpicErrs]] [[EpicRes]] [[Medium]]
