// epi/script/infra/epics.go
package main
import ("fmt"; "go/ast"; "go/parser"; "go/token"; "go/types"; "os"; "path"; "path/filepath"; "sort"; "strings"; "epi/script/format")
// сборка кода из темы (epic): концепт файла — в Taxon File и папка (Script — сама папка script), имя файла — имя концепта, последний «-» — точка (clstr_test-go → clstr_test.go);
// файл — код концепта файла, за ним трансклюзии {{Имя}} и свои блоки ``` по порядку, построчно; код script — файлы по шаблонам epicGlobs; сверка с файлом побайтно
// epicC: epic Тема — собрать код из темы и сверить с файлами script; ответ — расхождения строками, пусто — тема совпадает с кодом;
// ссылки [[ ]] под кодом концептов Go — из вызовов (epicLinks): тема текущая — записываются (в ответе — что изменилось), иначе — только расхождения
func (q *Medium) epicC(arg format.Value) (format.Value, bool) {
if arg.Kind != format.Term {q.in.RawErr = fmt.Errorf("epic Тема — имя темы"); return format.Value{}, false}
dir := filepath.Join(q.themaRoot(), arg.Text)
if !exists(dir) {q.in.RawErr = fmt.Errorf("темы %s нет", arg.Text); return format.Value{}, false}
idx := themeIndex(dir)
out, files, segs := epicCheck(idx, q.dir)
out = append(out, q.epicLinked(idx, segs, epicLinks(files, segs), format.SameTerm(arg.Text, q.theme))...)
sort.Strings(out); return strList(out), true }
// epicCheck: собрать код из темы idx и сверить с файлами папки script dir — расхождения, собранные файлы (путь → текст) и части
func epicCheck(idx map[string]string, dir string) ([]string, map[string]string, map[string][]epicSeg) {
var out []string
seen := map[string]bool{}
files, segs := map[string]string{}, map[string][]epicSeg{}
for _, p := range idx {
	text, rel, ss, err := epicFile(idx, p)
	if rel == "" {continue}
	seen[rel] = true
	if err == nil {files[rel], segs[rel] = text, ss; err = epicSame(text, filepath.Join(dir, rel))}
	if err != nil {out = append(out, rel+": "+err.Error())}}
for _, rel := range epicSources(dir) {if !seen[rel] {out = append(out, rel+": нет концепта файла")}}
return out, files, segs }
// epicFile: файл из концепта файла p (epicPath) — собранный текст, путь от папки script и части (чей код с какой строки; имя — как в трансклюзии, с прописной: со строчной — препозиция); кода в md нет — файл целиком в спутнике того же типа (favicon.svg — в svg); не концепт файла — rel пусто
func epicFile(idx map[string]string, p string) (string, string, []epicSeg, error) {
rel := epicPath(p)
if rel == "" {return "", "", nil, nil}
code, rest, ok := mdCode(p)
if !ok {
	sat := strings.TrimSuffix(p, ".uic") + path.Ext(rel)
	if b, err := os.ReadFile(sat); err == nil && path.Ext(rel) != ".md" {return string(b), rel, nil, nil}
	return "", rel, nil, fmt.Errorf("у концепта файла %s нет кода", conceptName(p, ""))}
own := conceptName(p, "")
parts, segs, line := []string(nil), []epicSeg(nil), 1
part := func(name, c string) {parts = append(parts, c); segs = append(segs, epicSeg{name, line}); line += strings.Count(c, "\n") + 1}
part(own, code)
block, in := []string(nil), false
for _, l := range strings.Split(rest, "\n") {
	if l == "```" {
		if in {part(own, strings.Join(block, "\n"))}
		block, in = nil, !in; continue}
	if in {block = append(block, l); continue}
	for _, m := range epicTranscl.FindAllStringSubmatch(l, -1) {
		cp := idx[strings.ToLower(m[1])]
		if cp == "" {return "", rel, nil, fmt.Errorf("нет концепта %s", m[1])}
		c, _, ok := mdCode(cp)
		if !ok {return "", rel, nil, fmt.Errorf("у концепта %s нет кода", m[1])}
		part(capital(m[1]), c)}}
return strings.Join(parts, "\n") + "\n", rel, segs, nil }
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
// epicPath: путь файла концепта p от папки script — Taxon: File и одна папка; не код script (epicGlobs) — пусто
func epicPath(p string) string {
tx := readLink(p, "Taxon")
if !has(tx, "File") {return ""}
dirs := without(tx, "File")
if len(dirs) != 1 {return ""}
stem := strings.ToLower(strings.TrimSuffix(filepath.Base(p), ".uic"))
i := strings.LastIndex(stem, "-")
if i <= 0 {return ""}
dir := strings.ToLower(dirs[0])
if dir == "script" {dir = ""}
rel := path.Join(dir, stem[:i]+"."+stem[i+1:])
for _, g := range epicGlobs {if ok, _ := path.Match(g, rel); ok {return rel}}
return "" }
// epicSources: файлы кода script по шаблонам epicGlobs, путь от папки script
func epicSources(dir string) []string {
var out []string
for _, g := range epicGlobs {
	ms, _ := filepath.Glob(filepath.Join(dir, filepath.FromSlash(g)))
	for _, m := range ms {r, _ := filepath.Rel(dir, m); out = append(out, filepath.ToSlash(r))}}
return out }
// epicLinks: связи концептов кода Go по собранным файлам files и частям segs — концепт → концепты, чьи объявления уровня пакета и методы он использует
// (поля и локальные имена — нет); типы проверяются только в пакетах epi/script, ошибки проверки не мешают; ключ — имя концепта строчными
func epicLinks(files map[string]string, segs map[string][]epicSeg) map[string][]string {
fset := token.NewFileSet()
pkgs := map[string][]*ast.File{}
for rel, text := range files {
	if !strings.HasSuffix(rel, ".go") {continue}
	if f, _ := parser.ParseFile(fset, rel, text, 0); f != nil {pkgs[path.Dir(rel)] = append(pkgs[path.Dir(rel)], f)}}
info := &types.Info{Uses: map[*ast.Ident]types.Object{}}
done := map[string]*types.Package{}
var check func(dir string) *types.Package
check = func(dir string) *types.Package {
	if p, ok := done[dir]; ok {return p}
	done[dir] = nil
	conf := types.Config{Error: func(error) {}, Importer: epicImp(func(p string) (*types.Package, error) {
		if d, ok := strings.CutPrefix(p, "epi/script/"); ok {if x := check(d); x != nil {return x, nil}}
		return nil, fmt.Errorf("%s не проверяется", p)})}
	p, _ := conf.Check("epi/script/"+dir, fset, pkgs[dir], info)
	done[dir] = p; return p}
for dir := range pkgs {check(dir)}
owner := func(pos token.Pos) string {
	ps, name := fset.Position(pos), ""
	for _, s := range segs[ps.Filename] {if s.from <= ps.Line {name = s.name}}; return name}
set := map[string]map[string]string{}
for id, o := range info.Uses {
	if f, ok := o.(*types.Func); ok {o = f.Origin()}
	if o.Pkg() == nil || !strings.HasPrefix(o.Pkg().Path(), "epi/script/") {continue}
	if f, ok := o.(*types.Func); !(ok && f.Type().(*types.Signature).Recv() != nil) && o.Parent() != o.Pkg().Scope() {continue}
	from, to := owner(id.Pos()), owner(o.Pos())
	if from == "" || to == "" || format.SameTerm(from, to) {continue}
	k := strings.ToLower(from)
	if set[k] == nil {set[k] = map[string]string{}}
	set[k][strings.ToLower(to)] = to}
out := map[string][]string{}
for k, m := range set {
	for _, n := range m {out[k] = append(out[k], n)}
	sort.Slice(out[k], func(i, j int) bool {return strings.ToLower(out[k][i]) < strings.ToLower(out[k][j])})}
return out }
// epicLinked: строка ссылок под кодом концептов Go — вычисленные связи ls; строка ссылок — последняя после кода, только из [[Имя]];
// write — записать md (Links следом, writeSat), иначе — только расхождения; после кода не только ссылки — не записывается
func (q *Medium) epicLinked(idx map[string]string, segs map[string][]epicSeg, ls map[string][]string, write bool) []string {
var out []string
done := map[string]bool{}
for rel, ss := range segs {
	if !strings.HasSuffix(rel, ".go") {continue}
	for _, s := range ss {
		k := strings.ToLower(s.name)
		if done[k] {continue}
		done[k] = true
		code, rest, _ := mdCode(idx[k])
		lines := strings.Split(strings.TrimRight(rest, "\n"), "\n")
		var have []string
		if last := strings.TrimSpace(lines[len(lines)-1]); reLinks.MatchString(last) {
			have, lines = strings.Fields(strings.NewReplacer("[[", " ", "]]", " ").Replace(last)), lines[:len(lines)-1]}
		want := ls[k]
		var diff []string
		for _, n := range want {if !has(have, n) {diff = append(diff, "+"+n)}}
		for _, n := range have {if !has(want, n) {diff = append(diff, "−"+n)}}
		if len(diff) == 0 {continue}
		d := strings.Join(diff, " ")
		if !write {out = append(out, s.name+": связи "+d); continue}
		if strings.TrimSpace(strings.Join(lines, "\n")) != "" {out = append(out, s.name+": связи не записаны — после кода не только ссылки; "+d); continue}
		text := "```\n" + code + "\n```"
		if len(want) > 0 {text += "\n[[" + strings.Join(want, "]] [[") + "]]\n"}
		if err := q.writeSat(s.name, "md", text); err != nil {out = append(out, s.name+": "+err.Error()); continue}
		out = append(out, s.name+": связи записаны "+d)}}
return out }
