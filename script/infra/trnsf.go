// epi/script/infra/trnsf.go
package main
import ("fmt"; "os"; "path/filepath"; "strconv"; "strings"; "epi/script/disp"; "epi/script/format")
// трансформации концептов: clone, rename, import, union — файлы, спутники и связи
// clone: clone [ Исходный Новый ] — файл, спутники и img/<имя>.* под новым именем в папку исходного; у активного фрейма имя исходного в теле и параметрах — новое (swapBody)
// прямые списки — те же, у целей клон в обратных, обратные клона пусты; ответ — имя клона
func (q *Medium) clone(arg format.Value) (format.Value, bool) {
if q.theme == "" || arg.Kind != format.Array || len(arg.Items) != 2 || arg.Items[0].Kind != format.Term || arg.Items[1].Kind != format.Term {return format.Value{}, false}
src, name := q.cidx[strings.ToLower(arg.Items[0].Text)], capital(arg.Items[1].Text)
if src == "" {return q.renameRoot(arg.Items[0].Text, name)}
if q.checkName(name) != nil {q.in.RawErr = fmt.Errorf("имя %s — с прописной буквы, без пробелов", name); return format.Value{}, false}
if q.conceptPath(name) != "" {q.in.RawErr = fmt.Errorf("концепт %s уже есть", name); return format.Value{}, false}
dst := filepath.Join(filepath.Dir(src), strings.ToLower(name)+".uic")
files := conceptFiles(src, dst)
for _, f := range files {if exists(f[1]) {return format.Value{}, false}}
for _, f := range files {if err := copyFile(f[0], f[1]); err != nil {return format.Value{}, false}}
if err := q.swapBody(dst, arg.Items[0].Text, name); err != nil {q.in.RawErr = err; return format.Value{}, false}
q.adopt(name, dst); return format.Value{Kind: format.Term, Text: name}, true }
// swapBody: у активного фрейма (есть Corpus) имя old в теле и параметрах — новое: Old.X → New.X, Old → New (вызов, Ex); строки не меняются; clone — у клона, rename — у всех фреймов темы (swapBodies)
func (q *Medium) swapBody(path, old, name string) error {
body, ok := readCorpus(path)
if !ok {return nil}
for i, l := range body {if vs, err := format.Parse(l); err == nil {body[i] = format.Canon(swapName(vs, old, name))}}
if err := q.writeCorpus(path, body); err != nil {return err}
b, err := os.ReadFile(path)
if err != nil {return err}
lines, err := conceptLines(b)
if err != nil {return err}
for _, l := range lines {
	if !isParam(l) {continue}
	vs, err := format.Parse(strings.TrimSpace(l[strings.Index(l, ":")+1:]))
	if err != nil {continue}
	if nv := swapName(vs, old, name); format.Canon(nv) != format.Canon(vs) {if err := writeParam(path, lineKey(l), nv); err != nil {return err}}}; return nil }
// swapName: значения с именем old заменой на name — терм целиком и каждая часть поля (Old.Old → New.New); вглубь блоков
func swapName(vs []format.Value, old, name string) []format.Value {
out := make([]format.Value, len(vs))
for i, v := range vs {
	switch v.Kind {
	case format.Term: if format.SameTerm(v.Text, old) {v.Text = name}
	case format.Field, format.GetField:
		p := strings.TrimPrefix(v.Text, ":")
		parts := strings.Split(p, ".")
		for j := range parts {if format.SameTerm(parts[j], old) {parts[j] = name}}
		v.Text = strings.TrimSuffix(v.Text, p) + strings.Join(parts, ".")
	case format.Array, format.Object, format.Expr: v.Items = swapName(v.Items, old, name)}
	out[i] = v}; return out }
// replaceRefs: имя old → name во всех концептах темы (all — всех тем) и лексикона корней (radix) — в значениях refKeys,
// ссылках и трансклюзиях текстовых спутников
func (q *Medium) replaceRefs(old, name string, all bool) error {
swap := func(s string) string {return reToken.ReplaceAllStringFunc(s, func(t string) string {if format.SameTerm(t, old) {return name}; return t})}
mark := func(s string) string {return reRefMark.ReplaceAllStringFunc(s, func(m string) string {
	sub := reRefMark.FindStringSubmatch(m)
	if format.SameTerm(strings.TrimSpace(sub[2]), old) && (sub[1] == "[[") == (sub[3] == "]]") {return sub[1] + name + sub[3]}; return m})}
roots := []string{q.themaDir(), filepath.Join(q.dir, "lexic", "radix")}
if ts, _ := q.themes(); all {roots = roots[1:]; for _, t := range ts {roots = append(roots, filepath.Join(q.themaRoot(), t))}}
for _, r := range roots {
	err := filepath.WalkDir(r, func(path string, d os.DirEntry, err error) error {
		if err != nil {return nil}
		if d.IsDir() && d.Name() == "prtcl" {return filepath.SkipDir}
		if d.IsDir() || !strings.HasSuffix(path, ".uic") {return nil}
		b, err := os.ReadFile(path)
		if err != nil {return err}
		lines, err := conceptLines(b)
		if err != nil {return nil}
		changed := false
		for i, l := range lines {
			if !isParam(l) || !has(refKeys, lineKey(l)) {continue}
			k := strings.Index(l, ":")
			if v := l[:k] + swap(l[k:]); v != l {lines[i], changed = dedupe(v), true}}
		if changed {if err := writeLines(path, lines); err != nil {return err}}
		for _, t := range qwestTypes {
			sp := strings.TrimSuffix(path, ".uic") + "." + t
			sb, err := os.ReadFile(sp)
			if err != nil {continue}
			if v := mark(string(sb)); v != string(sb) {if err := os.WriteFile(sp, []byte(v), 0644); err != nil {return err}}}; return nil})
	if err != nil {return err}}; return nil }
// rename: rename [ Старое Новое ] — файлы концепта, спутников и img/<имя>.* под новым именем; в телах активных фреймов темы — новое имя (swapBodies)
// в той же папке, имя заменяется во всех связях и в контенте, контекст темы заново; ответ — новое имя; концепта в теме нет — корень лексикона
func (q *Medium) rename(arg format.Value) (format.Value, bool) {
if q.theme == "" || arg.Kind != format.Array || len(arg.Items) != 2 || arg.Items[0].Kind != format.Term || arg.Items[1].Kind != format.Term {return format.Value{}, false}
src, name := q.cidx[strings.ToLower(arg.Items[0].Text)], capital(arg.Items[1].Text)
if src == "" {return q.renameRoot(arg.Items[0].Text, name)}
if q.checkName(name) != nil {q.in.RawErr = fmt.Errorf("имя %s — с прописной буквы, без пробелов", name); return format.Value{}, false}
if p := q.conceptPath(name); p != "" && !strings.EqualFold(arg.Items[0].Text, name) {q.in.RawErr = fmt.Errorf("концепт %s уже есть", name); return format.Value{}, false}
old := conceptName(src, "")
dst := filepath.Join(filepath.Dir(src), strings.ToLower(name)+".uic")
if dst != src {
	files := conceptFiles(src, dst)
	for _, f := range files {if exists(f[1]) {return format.Value{}, false}}
	for _, f := range files {if err := os.Rename(f[0], f[1]); err != nil {return format.Value{}, false}}}
if err := q.replaceRefs(old, name, false); err != nil {return format.Value{}, false}
if err := q.swapBodies(old, name); err != nil {q.in.RawErr = err; return format.Value{}, false}
q.indexConcepts()
q.env = disp.NewEnv(nil)
if q.loadAliases() != nil || q.loadConcepts() != nil {return format.Value{}, false}; return format.Value{Kind: format.Term, Text: name}, true }
// swapBodies: имя old → name в телах и параметрах активных фреймов темы (вызовы, полные имена)
func (q *Medium) swapBodies(old, name string) error {
return filepath.WalkDir(q.themaDir(), func(path string, d os.DirEntry, err error) error {
	if err != nil {return nil}
	if d.IsDir() && d.Name() == "prtcl" {return filepath.SkipDir}
	if d.IsDir() || !strings.HasSuffix(path, ".uic") {return nil}; return q.swapBody(path, old, name)}) }
// conceptFiles: пары «откуда → куда» для концепта src → dst — файл, спутники, img/<имя>.*
func conceptFiles(src, dst string) [][2]string {
sb, db := strings.TrimSuffix(src, ".uic"), strings.TrimSuffix(dst, ".uic")
files := [][2]string{{src, dst}}
for _, t := range satTypes {if exists(sb + "." + t) {files = append(files, [2]string{sb + "." + t, db + "." + t})}}
sn, dn := filepath.Join(filepath.Dir(src), "img", filepath.Base(sb)), filepath.Join(filepath.Dir(dst), "img", filepath.Base(db))
for _, e := range []string{"png", "jpg", "jpeg", "webp", "gif", "ico"} {if exists(sn + "." + e) {files = append(files, [2]string{sn + "." + e, dn + "." + e})}}; return files }
// importC: import [ Тема Имя … ] — названные концепты, их синонимы, Taxon и Links (прямые
// и обратные) и ещё уровень связей; имеющиеся в теме пропускаются; файлы по тому же пути
// сначала все обратные списки пусты, потом прямые — у целей; ответ — число перенесённых
func (q *Medium) importC(arg format.Value) (format.Value, bool) {
if q.theme == "" || arg.Kind != format.Array || len(arg.Items) < 2 || arg.Items[0].Kind != format.Term {return format.Value{}, false}
src, ok := q.themeExists(arg.Items[0].Text)
if !ok {q.in.RawErr = fmt.Errorf("темы %s нет", arg.Items[0].Text); return format.Value{}, false}
if src == q.theme {q.in.RawErr = fmt.Errorf("%s — текущая тема", src); return format.Value{}, false}
sdir := filepath.Join(q.themaRoot(), src)
sidx := themeIndex(sdir)
var got []string
seen := map[string]bool{}
add := func(n string) bool {k := strings.ToLower(n); if seen[k] || sidx[k] == "" {return false}; seen[k] = true; got = append(got, k); return true}
links := func(k string) {
	p := sidx[k]
	as, _ := readLink(p, "Alias")
	for _, a := range as {add(a)}
	for _, l := range []string{"Taxon", "Links"} {d, i := readLink(p, l); for _, n := range append(d, i...) {add(n)}}}
for _, v := range arg.Items[1:] {
	if v.Kind != format.Term {return format.Value{}, false}
	if sidx[strings.ToLower(v.Text)] == "" {q.in.RawErr = fmt.Errorf("концепта %s в теме %s нет", v.Text, src); return format.Value{}, false}
	if add(v.Text) {links(strings.ToLower(v.Text))}}
for _, k := range append([]string{}, got...) {links(k)}
var done [][2]string
for _, k := range got {
	if q.cidx[k] != "" {continue}
	rel, _ := filepath.Rel(sdir, sidx[k])
	dst := filepath.Join(q.themaDir(), rel)
	files := conceptFiles(sidx[k], dst)
	if exists(dst) {continue}
	for _, f := range files {if exists(f[1]) {continue}; os.MkdirAll(filepath.Dir(f[1]), 0755); if err := copyFile(f[0], f[1]); err != nil {q.in.RawErr = err; return format.Value{}, false}}
	q.cidx[k] = dst
	done = append(done, [2]string{conceptName(dst, ""), dst})}
for _, d := range done {clearInverse(d[1])}
for _, d := range done {q.relink(d[0], d[1])}; return format.Value{Kind: format.Integer, Text: strconv.Itoa(len(done))}, true }
// adopt: скопированный концепт name (файл dst) — в указатель и контекст, обратные списки пусты, у целей — в обратных
func (q *Medium) adopt(name, dst string) {clearInverse(dst); q.relink(name, dst) }
// clearInverse: обратные списки связей концепта — пусты (на скопированный никто не ссылается)
func clearInverse(dst string) {
b, _ := os.ReadFile(dst)
lines, _ := conceptLines(b)
for _, l := range lines {if _, ok := (&Medium{}).linkRoot(lineKey(l)); ok {d, _ := readLink(dst, lineKey(l)); writeLists(dst, lineKey(l), d, nil)}} }
// relink: у целей прямых списков концепт в обратных (свой обратный — как есть, прямой — заново); трансклюзии, контекст
func (q *Medium) relink(name, dst string) {
q.cidx[strings.ToLower(name)] = dst
b, _ := os.ReadFile(dst)
lines, _ := conceptLines(b)
for _, l := range lines {
	root, ok := q.linkRoot(lineKey(l))
	if !ok {continue}
	d, inv := readLink(dst, lineKey(l))
	writeLists(dst, lineKey(l), nil, inv)
	var pred []format.Value
	for _, n := range d {pred = append(pred, format.Value{Kind: format.Term, Text: n})}
	q.writeLink(name, lineKey(l), pred, root, true)}
if ns := q.transcl(dst); len(ns) > 0 {q.tidx[strings.ToLower(name)] = ns}
on, of := q.in.OnParam, q.in.OnFrame
q.in.OnParam, q.in.OnFrame = nil, nil
q.loadConceptsIn(q.in, q.env, dst)
q.in.OnParam, q.in.OnFrame = on, of }
// union: union [ Главный A B … ] — объединение без удаления (принцип 30.11: знание не удаляется): главного нет — заводится (как «Главный : []»),
// без Rank — становится таксоном (Rank : 0); у A, B … в Taxon добавляется главный (обратный список ведётся сам); в md главного дописываются
// трансклюзии {{A}} {{B}} … и строка ссылок [[A]] [[B]] … (то, что уже есть, — нет; Links — из ссылок); содержание A, B … не меняется; ответ — имя главного
func (q *Medium) union(arg format.Value) (format.Value, bool) {
if q.theme == "" || arg.Kind != format.Array || len(arg.Items) < 2 {return format.Value{}, false}
var ns []string
for i, v := range arg.Items {
	if v.Kind != format.Term {return format.Value{}, false}
	if has(ns, v.Text) {q.in.RawErr = fmt.Errorf("%s — дважды", v.Text); return format.Value{}, false}
	if i > 0 && q.cidx[strings.ToLower(v.Text)] == "" {q.in.RawErr = fmt.Errorf("концепта %s в теме нет", v.Text); return format.Value{}, false}
	ns = append(ns, v.Text)}
fail := func(err error) (format.Value, bool) {q.in.RawErr = err; return format.Value{}, false}
main := ns[0]
if p := q.cidx[strings.ToLower(main)]; p != "" {main = conceptName(p, "")} else if err := q.writeBody(main, nil); err != nil {return fail(err)}
if setting(q.conceptFile(main), "Rank") == "" {if err := q.writeConcept(main, "Rank", []format.Value{{Kind: format.Integer, Text: "0"}}); err != nil {return fail(err)}}
md, _ := os.ReadFile(q.satFile(main, "md", false))
text, refs := strings.TrimRight(string(md), "\n"), ""
for _, n := range ns[1:] {
	n = conceptName(q.cidx[strings.ToLower(n)], "")
	ts, _ := readLink(q.conceptFile(n), "Taxon")
	if !has(ts, main) {if err := q.writeConcept(n, "Taxon", []format.Value{listBlock(append(ts, main))}); err != nil {return fail(err)}}
	if !strings.Contains(text, "{{"+n+"}}") {text += "\n{{" + n + "}}"}
	if !strings.Contains(text, "[["+n+"]]") {refs += " [[" + n + "]]"}}
if refs != "" {text += "\n\n" + strings.TrimSpace(refs)}
if err := q.writeSat(main, "md", strings.TrimLeft(text, "\n")+"\n"); err != nil {return fail(err)}
q.indexConcepts()
q.env = disp.NewEnv(nil)
if q.loadAliases() != nil || q.loadConcepts() != nil {return format.Value{}, false}; return format.Value{Kind: format.Term, Text: main}, true }
// listBlock: блок имён «[ A B ]»
func listBlock(ns []string) format.Value {
v := format.Value{Kind: format.Array}
for _, n := range ns {v.Items = append(v.Items, format.Value{Kind: format.Term, Text: n})}; return v }
// dedupe: строка параметра — без повторов имён в каждом блоке (после замены имени, union)
func dedupe(l string) string {
k := strings.Index(l, ":")
vs, err := format.Parse(strings.TrimSpace(l[k+1:]))
if err != nil {return l}
for i, v := range vs {
	if v.Kind != format.Array {continue}
	var items []format.Value
	for _, x := range v.Items {
		dup := false
		for _, y := range items {if x.Kind == format.Term && y.Kind == format.Term && format.SameTerm(x.Text, y.Text) {dup = true}}
		if !dup {items = append(items, x)}}
	vs[i].Items = items}; return lineKey(l) + " : " + format.Canon(vs) }
// renameRoot: корень lexic/radix old → name: файл по буквам нового имени, имя заменяется в связях и контенте всех тем; ответ — новое имя
func (q *Medium) renameRoot(old, name string) (format.Value, bool) {
rad := filepath.Join(q.dir, "lexic", "radix")
src := q.letterPath(rad, old)
if !exists(src) {q.in.RawErr = fmt.Errorf("концепта %s в теме нет, корня в лексиконе нет", old); return format.Value{}, false}
if q.checkName(name) != nil {q.in.RawErr = fmt.Errorf("имя %s — с прописной буквы, без пробелов", name); return format.Value{}, false}
dst := q.letterPath(rad, name)
if exists(dst) && !strings.EqualFold(old, name) {q.in.RawErr = fmt.Errorf("корень %s уже есть", name); return format.Value{}, false}
old = conceptName(src, "")
if dst != src {
	if err := os.MkdirAll(filepath.Dir(dst), 0755); err != nil {return format.Value{}, false}
	for _, f := range conceptFiles(src, dst) {if err := os.Rename(f[0], f[1]); err != nil {return format.Value{}, false}}
	for d := filepath.Dir(src); d != rad && os.Remove(d) == nil; d = filepath.Dir(d) {}}
if err := q.replaceRefs(old, name, true); err != nil {return format.Value{}, false}
q.env = disp.NewEnv(nil)
if q.loadAliases() != nil || q.loadConcepts() != nil {return format.Value{}, false}; return format.Value{Kind: format.Term, Text: name}, true }
