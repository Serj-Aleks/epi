```
// epicBin: сервер из записанного кода — go build ./infra в папку времени (прежние сборки, кроме запущенной, удаляются); ответ — путь собранного
func (q *Medium) epicBin() (string, error) {
self, _ := os.Executable()
olds, _ := filepath.Glob(filepath.Join(os.TempDir(), "epi-script-*"))
for _, o := range olds {if !strings.HasPrefix(self, o+string(filepath.Separator)) {os.RemoveAll(o)}}
d, err := os.MkdirTemp("", "epi-script-")
if err != nil {return "", err}
bin := filepath.Join(d, "script")
cmd := exec.Command("go", "build", "-o", bin, "./infra")
cmd.Dir = q.dir
if b, err := cmd.CombinedOutput(); err != nil {return "", fmt.Errorf("%v %s", err, strings.TrimSpace(string(b)))}
return bin, nil }
```
[[Medium]]
