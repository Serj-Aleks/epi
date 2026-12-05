// epi/script/infra/epics.go
package main
import ("fmt"; "go/ast"; "go/parser"; "go/token"; "go/types"; "log"; "os"; "os/exec"; "path"; "path/filepath"; "sort"; "strconv"; "strings"; "epi/script/format")
// сборка кода из темы (epic): концепт файла — в Taxon File и папка (Script — сама папка script), имя файла — имя концепта, последний «-» — точка (clstr_test-go → clstr_test.go);
// файл — код концепта файла, за ним трансклюзии {{Имя}} и свои блоки ``` по порядку, построчно; код script — файлы по шаблонам epicGlobs; сверка с файлом побайтно
// epicC: epic Тема — собрать код из темы и сверить с файлами script; ответ — расхождения строками, пусто — тема совпадает с кодом;
// ссылки [[ ]] под кодом концептов Go — из вызовов (epicLinks): тема текущая — записываются (в ответе — что изменилось), иначе — только расхождения
func (q *Medium) epicC(arg format.Value) (format.Value, bool) {
if arg.Kind != format.Term {q.in.RawErr = fmt.Errorf("epic Тема — имя темы"); return format.Value{}, false}
dir := filepath.Join(q.themaRoot(), arg.Text)
if !exists(dir) {q.in.RawErr = fmt.Errorf("темы %s нет", arg.Text); return format.Value{}, false}
idx := themeIndex(dir)
r := epicCheck(idx, q.dir)
cur, out := format.SameTerm(arg.Text, q.theme), r.out
if cur && r.whole {q.epicErr = nil}
if cur && r.whole && len(r.changed) > 0 {
	b, ok := q.epicBuild(r)
	if ok {
		out = b
		if os.Getenv("EPI_NEXT") == "" {out = append(out, "перезапустите сервер")} else if bin, err := q.epicBin(); err != nil {out = append(out, "сервер не собрался: "+err.Error())} else {q.restart = bin; out = append(out, "перезапуск")}
	} else {out = append(out, b...)}}
out = append(out, q.epicLinked(idx, r.segs, epicAllLinks(r.files, r.segs), cur)...)
sort.Strings(out); return strList(out), true }
// epicCheck: собрать код из темы idx и сверить с файлами папки script dir
func epicCheck(idx map[string]string, dir string) epicRes {
r := epicRes{files: map[string]string{}, segs: map[string][]epicSeg{}, whole: true}
seen := map[string]bool{}
for _, p := range idx {
	text, rel, ss, err := epicFile(idx, p)
	if rel == "" {continue}
	seen[rel] = true
	if err != nil {r.out, r.whole = append(r.out, rel+": "+err.Error()), false; continue}
	r.files[rel], r.segs[rel] = text, ss
	if err := epicSame(text, filepath.Join(dir, rel)); err != nil {r.out, r.changed = append(r.out, rel+": "+err.Error()), append(r.changed, rel)}}
for _, rel := range epicSources(dir) {if !seen[rel] {r.out, r.whole = append(r.out, rel+": нет концепта файла"), false}}
sort.Strings(r.changed); return r }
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
// restartWith: перезапуск — путь собранного сервера bin сторожу (файл EPI_NEXT, supervise) и выход с кодом 3: сторож запускает новый сервер; сторожа нет — этот работает дальше
func restartWith(bin string) {
next := os.Getenv("EPI_NEXT")
if next == "" {log.Printf("перезапуск: нет сторожа — перезапустите сервер"); return}
if err := os.WriteFile(next, []byte(bin), 0644); err != nil {log.Printf("перезапуск: %v", err); return}
log.Printf("перезапуск: новый код")
os.Exit(3) }
// epicErrs: вывод go с ошибкой — строки «файл:строка: сообщение» переводятся в «Концепт, строка N: сообщение» по частям сборки segs (тесты пишут файл без папки); таких нет — последние строки вывода;
// второй ответ — те же ошибки по концептам (ключ — имя строчными, «шаг, строка N: сообщение») для карточки
func epicErrs(step, text string, segs map[string][]epicSeg) ([]string, map[string][]string) {
var out, raw []string
by := map[string][]string{}
for _, l := range strings.Split(strings.TrimSpace(text), "\n") {
	raw = append(raw, l)
	m := reGoErr.FindStringSubmatch(l)
	if m == nil {continue}
	rel := m[1]
	if _, ok := segs[rel]; !ok {for k := range segs {if strings.HasSuffix(k, "/"+rel) {rel = k}}}
	n, _ := strconv.Atoi(m[2])
	name, from := "", 0
	for _, s := range segs[rel] {if s.from <= n {name, from = s.name, s.from}}
	if name == "" {out = append(out, step+": "+rel+":"+m[2]+": "+m[3]); continue}
	out = append(out, fmt.Sprintf("%s: %s, строка %d: %s", step, name, n-from+1, m[3]))
	by[strings.ToLower(name)] = append(by[strings.ToLower(name)], fmt.Sprintf("%s, строка %d: %s", step, n-from+1, m[3]))}
if len(out) > 0 {return out, by}
if len(raw) > 10 {raw = raw[len(raw)-10:]}
for i := range raw {raw[i] = step + ": " + raw[i]}; return raw, by }
// copyTree: копия файла или папки src в dst со всем содержимым (epicBuild)
func copyTree(src, dst string) error {
return filepath.WalkDir(src, func(p string, d os.DirEntry, err error) error {
	if err != nil {return err}
	if d.IsDir() {return nil}
	rel, _ := filepath.Rel(src, p)
	return copyFile(p, filepath.Join(dst, rel)) }) }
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
// epicAllLinks: связи концептов кода — Go (epicLinks) и js (epicLinksJS)
func epicAllLinks(files map[string]string, segs map[string][]epicSeg) map[string][]string {
ls := epicLinks(files, segs)
for k, v := range epicLinksJS(files, segs) {ls[k] = v}
return ls }
// epicLinksJS: связи концептов кода js по собранным файлам files и частям segs — имя верхнего уровня (первое объявление в коде концепта) — концепт;
// концепт → концепты, чьи имена встречаются в его коде (не в строках и комментариях, не после точки, не объявленные в нём самом и не его параметры); ключ — имя концепта строчными
func epicLinksJS(files map[string]string, segs map[string][]epicSeg) map[string][]string {
decl, body := map[string]string{}, map[string][]string{}
for rel, text := range files {
	if !strings.HasSuffix(rel, ".js") {continue}
	ls, ss := strings.Split(jsCode(text), "\n"), segs[rel]
	for i, s := range ss {
		end := len(ls)
		if i+1 < len(ss) {end = ss[i+1].from - 1}
		if s.from-1 >= end || s.from < 1 {continue}
		part := ls[s.from-1 : end]
		body[s.name] = append(body[s.name], part...)
		if i == 0 {continue}
		for _, l := range part {if strings.TrimSpace(l) == "" {continue}; if m := reJsDecl.FindStringSubmatch(l); m != nil {decl[m[1]] = s.name}; break}}}
out := map[string][]string{}
for name, ls := range body {
	own := map[string]bool{}
	first := true
	for _, l := range ls {
		if strings.TrimSpace(l) == "" {continue}
		if first {first = false; if m := reJsParams.FindStringSubmatch(l); m != nil {for _, w := range reJsName.FindAllString(m[1], -1) {own[w] = true}}; continue}
		for _, m := range reJsDecl.FindAllStringSubmatch(l, -1) {own[m[1]] = true}}
	seen := map[string]bool{}
	for _, l := range ls {
		for _, loc := range reJsName.FindAllStringIndex(l, -1) {
			if loc[0] > 0 && l[loc[0]-1] == '.' {continue}
			w := l[loc[0]:loc[1]]
			to, ok := decl[w]
			if !ok || own[w] || format.SameTerm(to, name) || seen[strings.ToLower(to)] {continue}
			seen[strings.ToLower(to)] = true
			out[strings.ToLower(name)] = append(out[strings.ToLower(name)], to)}}
	k := strings.ToLower(name)
	sort.Slice(out[k], func(i, j int) bool {return strings.ToLower(out[k][i]) < strings.ToLower(out[k][j])})}
return out }
// jsCode: текст js без строк и комментариев — их символы заменяются пробелами, переводы строк остаются (номера строк те же); в шаблоне `…${…}…` код подстановки остаётся
func jsCode(text string) string {
b := []rune(text)
blank := func(i int) {if b[i] != '\n' {b[i] = ' '}}
var tpl []int // глубина скобок в подстановках открытых шаблонов
for i := 0; i < len(b); i++ {
	c := b[i]
	switch {
	case c == '/' && i+1 < len(b) && b[i+1] == '/':
		for ; i < len(b) && b[i] != '\n'; i++ {blank(i)}
	case c == '/' && i+1 < len(b) && b[i+1] == '*':
		for ; i < len(b) && !(b[i] == '*' && i+1 < len(b) && b[i+1] == '/'); i++ {blank(i)}
		if i+1 < len(b) {blank(i); i++; blank(i)}
	case c == '"' || c == '\'':
		blank(i)
		for i++; i < len(b) && b[i] != c && b[i] != '\n'; i++ {if b[i] == '\\' && i+1 < len(b) {blank(i); i++}; blank(i)}
		if i < len(b) {blank(i)}
	case c == '`' || (c == '}' && len(tpl) > 0 && tpl[len(tpl)-1] == 0):
		if c == '}' {tpl = tpl[:len(tpl)-1]}
		blank(i)
		for i++; i < len(b) && b[i] != '`' && !(b[i] == '$' && i+1 < len(b) && b[i+1] == '{'); i++ {if b[i] == '\\' && i+1 < len(b) {blank(i); i++}; blank(i)}
		if i < len(b) && b[i] == '$' {blank(i); i++; blank(i); tpl = append(tpl, 0)} else if i < len(b) {blank(i)}
	case c == '{' && len(tpl) > 0: tpl[len(tpl)-1]++
	case c == '}' && len(tpl) > 0: tpl[len(tpl)-1]--}}
return string(b) }
// epicLinked: строка ссылок под кодом концептов Go и js — вычисленные связи ls; строка ссылок — последняя после кода, только из [[Имя]];
// write — записать md (Links следом, writeSat), иначе — только расхождения; прочий текст после кода (трансклюзии концепта файла) остаётся, строка ссылок — последней
func (q *Medium) epicLinked(idx map[string]string, segs map[string][]epicSeg, ls map[string][]string, write bool) []string {
var out []string
done := map[string]bool{}
for rel, ss := range segs {
	if !strings.HasSuffix(rel, ".go") && !strings.HasSuffix(rel, ".js") {continue}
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
		text := "```\n" + code + "\n```"
		if b := strings.TrimRight(strings.Join(lines, "\n"), "\n"); strings.TrimSpace(b) != "" {text += "\n" + b + "\n"} else if len(want) > 0 {text += "\n"}
		if len(want) > 0 {text += "[[" + strings.Join(want, "]] [[") + "]]\n"}
		if err := q.writeSat(s.name, "md", text); err != nil {out = append(out, s.name+": "+err.Error()); continue}
		out = append(out, s.name+": связи записаны "+d)}}
return out }
