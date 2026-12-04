```
// TestPrepos: у каждого интерпретатора ядра описание в системном словаре — sdict/<Буква>/<имя>.uic, одна модель Prepos — его препозиции по порядку литер; лишних описаний нет
func TestPrepos(t *testing.T) {
in := disp.New(10, nil)
names := map[string]bool{}
for _, f := range in.Frames {
	names[f.Name] = true
	ps := make([]string, 0, len(f.Kernel))
	for p := range f.Kernel {ps = append(ps, p)}
	sort.Strings(ps)
	p := filepath.Join("../sdict", strings.ToUpper(f.Name[:1]), f.Name+".uic")
	b, err := os.ReadFile(p)
	var got []string
	if err == nil {ms, _, e := disp.ReadModels(b); err = e; got = disp.ParamLines(ms)}
	if want := "Prepos : [ " + strings.Join(ps, " ") + " ]"; err != nil || len(got) != 1 || got[0] != want && got[0] != "Prepos : "+strings.Join(ps, " ") {t.Errorf("%s: %q, нужно %q", p, got, want)}}
filepath.WalkDir("../sdict", func(p string, d fs.DirEntry, err error) error {
	if err != nil || d.IsDir() || !strings.HasSuffix(p, ".uic") {return err}
	if b, _ := os.ReadFile(p); strings.HasPrefix(string(b), "Prepos :") && !names[strings.TrimSuffix(filepath.Base(p), ".uic")] {t.Errorf("%s: такого интерпретатора в ядре нет", p)}; return nil}) }
```
[[New]] [[ParamLines]] [[ReadModels]]
