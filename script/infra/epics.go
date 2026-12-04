// epi/script/infra/epics.go
package main
import ("fmt"; "os"; "path/filepath"; "sort"; "strings"; "epi/script/format")
// сборка кода из темы (epic): концепт файла — первая строка его кода путь «// epi/script/<файл>» или «// script/<файл>», за кодом — трансклюзии {{Имя}} и свои блоки ``` по порядку;
// файл — код концепта файла, коды включённых концептов и свои блоки, построчно; сверка с файлом в папке script побайтно
// epicC: epic Тема — собрать код из темы и сверить с файлами script; ответ — расхождения строками, пусто — тема совпадает с кодом
func (q *Medium) epicC(arg format.Value) (format.Value, bool) {
if arg.Kind != format.Term {q.in.RawErr = fmt.Errorf("epic Тема — имя темы"); return format.Value{}, false}
dir := filepath.Join(q.themaRoot(), arg.Text)
if !exists(dir) {q.in.RawErr = fmt.Errorf("темы %s нет", arg.Text); return format.Value{}, false}
idx := themeIndex(dir)
var out []string
seen := map[string]bool{}
for _, p := range idx {
	text, rel, err := epicFile(idx, p)
	if rel == "" {continue}
	seen[rel] = true
	if err == nil {err = epicSame(text, filepath.Join(q.dir, rel))}
	if err != nil {out = append(out, rel+": "+err.Error())}}
for _, rel := range epicSources(q.dir) {if !seen[rel] {out = append(out, rel+": нет концепта файла")}}
sort.Strings(out); return strList(out), true }
// epicFile: файл из концепта файла p — собранный текст и путь от папки script; не концепт файла — rel пусто
func epicFile(idx map[string]string, p string) (string, string, error) {
code, rest, ok := mdCode(p)
if !ok {return "", "", nil}
first, _, _ := strings.Cut(code, "\n")
tok, _, _ := strings.Cut(strings.TrimPrefix(first, "// "), " ")
_, rel, ok := strings.Cut(tok, "script/")
if !strings.HasPrefix(first, "// ") || !ok || rel == "" {return "", "", nil}
parts, block, in := []string{code}, []string(nil), false
for _, l := range strings.Split(rest, "\n") {
	if l == "```" {
		if in {parts = append(parts, strings.Join(block, "\n"))}
		block, in = nil, !in; continue}
	if in {block = append(block, l); continue}
	for _, m := range epicTranscl.FindAllStringSubmatch(l, -1) {
		cp := idx[strings.ToLower(m[1])]
		if cp == "" {return "", rel, fmt.Errorf("нет концепта %s", m[1])}
		c, _, ok := mdCode(cp)
		if !ok {return "", rel, fmt.Errorf("у концепта %s нет кода", m[1])}
		parts = append(parts, c)}}
return strings.Join(parts, "\n") + "\n", rel, nil }
// epicSame: собранный текст и файл path — побайтно; расхождение — первая разная строка
func epicSame(text, path string) error {
b, err := os.ReadFile(path)
if err != nil {return fmt.Errorf("нет файла в коде")}
if string(b) == text {return nil}
a, c := strings.Split(text, "\n"), strings.Split(string(b), "\n")
i := 0
for i < len(a) && i < len(c) && a[i] == c[i] {i++}
x, y := []rune(""), []rune("")
if i < len(a) {x = []rune(a[i])}
if i < len(c) {y = []rune(c[i])}
k := 0
for k < len(x) && k < len(y) && x[k] == y[k] {k++}
cut := func(r []rune, end bool) string {
	if end {return "конец"}
	f := max(0, k-20)
	t := min(len(r), f+70)
	s := string(r[f:t])
	if f > 0 {s = "…" + s}
	if t < len(r) {s += "…"}; return s}
return fmt.Errorf("строка %d — в теме «%s», в коде «%s»", i+1, cut(x, i >= len(a)), cut(y, i >= len(c))) }
// mdCode: код концепта — первый блок ``` в начале его md (до строки ```) и текст после блока; нет — false
func mdCode(p string) (string, string, bool) {
b, err := os.ReadFile(strings.TrimSuffix(p, ".uic") + ".md")
if err != nil || !strings.HasPrefix(string(b), "```\n") {return "", "", false}
ls := strings.Split(string(b)[4:], "\n")
for i, l := range ls {if l == "```" {return strings.Join(ls[:i], "\n"), strings.Join(ls[i+1:], "\n"), true}}
return "", "", false }
// epicSources: файлы кода script — Go в format, disp, infra, proba и js в infra, путь от папки script
func epicSources(dir string) []string {
var out []string
for _, g := range []string{"format/*.go", "disp/*.go", "infra/*.go", "proba/*.go", "infra/*.js"} {
	ms, _ := filepath.Glob(filepath.Join(dir, g))
	for _, m := range ms {r, _ := filepath.Rel(dir, m); out = append(out, filepath.ToSlash(r))}}
return out }
