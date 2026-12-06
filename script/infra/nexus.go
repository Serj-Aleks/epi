// epi/script/infra/nexus.go
package main
import ("fmt"; "log"; "path/filepath"; "sort"; "strconv"; "strings"; "epi/script/arca"; "epi/script/disp"; "epi/script/format")
// связи концептов — Taxon, Links, Attrib, Preposit, Radix; в файле — только прямой список (Жёлтый.Taxon : [ Цвет ]);
// обратный вычисляется: у темы — указатель в памяти (invIndex), у корней лексикона — по всем темам (radixIndex)
// linkRoot: где цели связи — Taxon, Links, Attrib, Preposit в теме; Radix — в теме, если есть, иначе в lexic
func (q *Medium) linkRoot(param string) (string, bool) {
switch format.Key(param) {
case "Taxon", "Links", "Attrib", "Preposit": return q.themaDir(), true
case "Radix": return filepath.Join(q.dir, "lexic", "radix"), true}; return "", false }
// targetPath: файл цели t связи: концепт темы, если он есть, иначе — в root
func (q *Medium) targetPath(root, t string) string {
if p := q.conceptFile(t); arca.Exists(p) {return p}; return q.letterPath(root, t) }
// names: имена из предикации — блок [ A B ] или термы
func names(vs []format.Value) []string {
var ns []string
for _, v := range vs {
	if v.Kind == format.Array {ns = append(ns, names(v.Items)...)} else if v.Kind == format.Term {ns = append(ns, v.Text)}}; return ns }
// readLink: прямой список связи (и синонимов Alias) param в файле концепта path
func readLink(path, param string) []string {
b, err := arca.Read(path)
if err != nil {return nil}
lines, err := conceptLines(b)
if err != nil {return nil}
for _, l := range lines {
	if !disp.IsParam(l) || !format.SameTerm(disp.LineKey(l), param) {continue}
	vs, err := format.Parse(strings.TrimSpace(l[strings.Index(l, ":")+1:]))
	if err != nil || len(vs) == 0 {return nil}; return names(vs[:1])}; return nil }
// linkScan: прямые списки связей в тексте концепта — связь → имена; разбирается только правый слот связи (модели «l-<g> Связь» / «r-<g> A B» — слот без скобок, или «r-<g> [ A B ]»)
func linkScan(b []byte) map[string][]string {
out := map[string][]string{}
ls := strings.Split(string(b), "\n")
for i := 0; i+1 < len(ls); i++ {
	g, k, ok := strings.Cut(ls[i], " ")
	if !ok || !strings.HasPrefix(g, "l-") {continue}
	if _, link := (&Medium{}).linkRoot(strings.TrimSpace(k)); !link {continue}
	r, ok := strings.CutPrefix(ls[i+1], "r-"+g[2:])
	if !ok {continue}
	vs, err := format.Parse(r)
	if err != nil || len(vs) == 0 {continue}
	if vs[0].Kind == format.Array {vs = vs[:1]}
	out[format.Key(strings.TrimSpace(k))] = names(vs)}; return out }
// invIndex: обратные связи концептов files (имя → файл) — связь → цель (строчными) → кто ссылается, в алфавите
func invIndex(files map[string]string) map[string]map[string][]string {
inv := map[string]map[string][]string{}
for _, p := range files {
	b, err := arca.Read(p)
	if err != nil {continue}
	n := conceptName(p, "")
	for l, ts := range linkScan(b) {
		if inv[l] == nil {inv[l] = map[string][]string{}}
		for _, t := range ts {k := strings.ToLower(t); if !has(inv[l][k], n) {inv[l][k] = append(inv[l][k], n)}}}}
for _, m := range inv {for _, ns := range m {sort.Strings(ns)}}; return inv }
// invOf: обратный список связи param у концепта name, в алфавите темы — в теме; у корня лексикона (концепта темы с таким именем нет) обратный Radix — по всем темам
func (q *Medium) invOf(param, name string) []string {
l, k := format.Key(param), strings.ToLower(name)
out := append([]string(nil), q.inv[l][k]...)
if l == "Radix" && q.cidx[k] == "" {out = q.rootInv(name)}
sort.SliceStable(out, func(i, j int) bool {return q.aLess(out[i], out[j])}); return out }
// rootInv: концепты всех тем, у которых корень name в Radix (radixIndex)
func (q *Medium) rootInv(name string) []string {
if q.rinv == nil {q.radixIndex()}
return append([]string(nil), q.rinv[strings.ToLower(name)]...) }
// radixIndex: обратный Radix корней лексикона — проход по прямым спискам всех тем; цель, которая в той теме концепт, — не корень
func (q *Medium) radixIndex() {
q.rinv = map[string][]string{}
ts, _ := q.themes()
for _, t := range ts {
	idx := themeIndex(filepath.Join(q.themaRoot(), t))
	for k, ns := range invIndex(idx)["Radix"] {
		if idx[k] != "" {continue}
		for _, n := range ns {if !has(q.rinv[k], n) {q.rinv[k] = append(q.rinv[k], n)}}}}
for _, ns := range q.rinv {sort.Strings(ns)} }
// moveInverse: у связи param концепт frame ссылался на old, теперь на now — обратные списки в памяти (тема; корни — Radix на корень)
func (q *Medium) moveInverse(param, frame string, old, now []string) {
l := format.Key(param)
if q.inv[l] == nil {q.inv[l] = map[string][]string{}}
put := func(m map[string][]string, t string, on bool) {
	k := strings.ToLower(t)
	if on {if !has(m[k], frame) {m[k] = append(m[k], frame); sort.Strings(m[k])}; return}
	m[k] = without(m[k], frame)}
for _, t := range old {if !has(now, t) {put(q.inv[l], t, false); if l == "Radix" && q.rinv != nil && q.cidx[strings.ToLower(t)] == "" {put(q.rinv, t, false)}}}
for _, t := range now {put(q.inv[l], t, true); if l == "Radix" && q.rinv != nil && q.cidx[strings.ToLower(t)] == "" {put(q.rinv, t, true)}} }
// writeLists: строка связи «Param : [ прямой ]»
func (q *Medium) writeLists(path, param string, d []string) error {return q.writeParam(path, param, []format.Value{listBlock(d)}) }
// has, without: имя в списке; список без имени
func has(ns []string, n string) bool {for _, x := range ns {if format.SameTerm(x, n) {return true}}; return false }
func without(ns []string, n string) []string {
var out []string
for _, x := range ns {if !format.SameTerm(x, n) {out = append(out, x)}}; return out }
// writeLink: прямой список связи у frame; обратные — в памяти (moveInverse); цели, которой нет, заводится пустой концепт (в теме или корень в lexic),
// strict — не заводится (ссылки контента); Radix на себя — ошибка; у системного фрейма (sdict) — в концепт темы
func (q *Medium) writeLink(frame, param string, pred []format.Value, root string, strict bool) error {
if format.SameTerm(param, "Radix") {for _, n := range names(pred) {if format.SameTerm(n, frame) {return fmt.Errorf("%s не может быть своим корнем", frame)}}}
path := q.conceptPath(frame)
if path == "" || q.inSdict(path) {path = q.conceptFile(frame)}
old, d := readLink(path, param), names(pred)
if err := q.writeLists(path, param, d); err != nil {return err}
q.known(path)
f := conceptName(path, "")
for _, t := range d {
	tp := q.targetPath(root, t)
	if !arca.Exists(tp) && !strict {if err := arca.WriteLines(tp, nil); err != nil {return err}}
	if arca.Exists(tp) {q.known(tp)}}
q.moveInverse(param, f, old, d); return nil }
// nexusData: синонимы и связи концепта name (прямой и обратный списки) по файлам темы и лексикона; найден ли концепт
func (q *Medium) nexusData(name string) ([]string, map[string][2][]string, bool) {
paths := []string{q.conceptFile(name), q.letterPath(filepath.Join(q.dir, "lexic", "radix"), name)}
found := false
for _, p := range paths {if arca.Exists(p) {found = true}}
var alias []string
for _, p := range paths {pa := readLink(p, "Alias"); alias = append(alias, pa...)}
links := map[string][2][]string{}
for _, l := range linkOrder {
	var d, i []string
	for _, p := range paths {d = append(d, readLink(p, l)...)}
	if found {i = q.invOf(l, name)}
	if len(d)+len(i) > 0 {links[l] = [2][]string{d, i}}}; return alias, links, found }
// nexus: nexus Имя — ответ имя концепта, контекст показывает панель (граф и список)
func (q *Medium) nexus(arg format.Value) (format.Value, bool) {
if arg.Kind != format.Term || q.theme == "" {return format.Value{}, false}
p := q.conceptPath(arg.Text)
if p == "" {return format.Value{}, false}; return format.Value{Kind: format.Term, Text: conceptName(p, "")}, true }
// graphType: имя связи графа по значению настройки (без учёта регистра); "" — не связь
func graphType(v string) string {for _, t := range graphTypes {if strings.EqualFold(t, v) {return t}}; return "" }
// nexusGraph: граф — оси nw, wt, sw, nr: Radix, Attrib, Taxon, Preposit или по N-west, West, S-west, Nord
// слева и сверху обратные списки, справа и снизу прямые, остальное — extra; узлы — только существующие концепты;
// по Radix — и концепты других тем (корни общие), с темой
// соседи узла по той же связи — у входящего его прямой список, у исходящего обратный (в обоих есть центр), у центра — синонимы; Transcl вычисляется; Nord : Themes — ось тем
func (q *Medium) nexusGraph(name string, sys bool) map[string]any {
path := q.pathOf(name, sys)
if path == "" {return map[string]any{"found": false}}
mk := func(n string) (gnode, string, bool) {
	p := q.conceptPath(n)
	if p == "" {return gnode{}, "", false}
	g := gnode{Name: conceptName(p, ""), Color: setting(p, "Color")}
	if q.iconFile(n, false) != "" {g.Icon = "/api/icon?name=" + n}; return g, p, true}
var idx map[string]map[string]string
other := func(n string) string {
	if idx == nil {idx = map[string]map[string]string{}; ts, _ := q.themes(); for _, t := range ts {if t != q.theme {idx[t] = conceptIndex(filepath.Join(q.themaRoot(), t))}}}
	for t, ix := range idx {if c, ok := ix[strings.ToLower(n)]; ok && format.SameTerm(c, n) {return t}}; return ""}
resolve := func(ns []string, slot string, inv bool) []gnode {
	out := []gnode{}
	for _, n := range ns {
		g, p, ok := mk(n)
		if !ok {if slot == "Radix" {if t := other(n); t != "" {out = append(out, gnode{Name: n, Theme: t})}}; continue}
		if slot != "" {nd := readLink(p, slot); if inv {nd = q.invOf(slot, n)}; if slot == "Transcl" {d, i := q.inclLists(n); nd = d; if inv {nd = i}}; for _, x := range nd {
			if xg, _, ok := mk(x); ok {g.Neighbors = append(g.Neighbors, gnode{Name: xg.Name})} else if slot == "Radix" {if t := other(x); t != "" {g.Neighbors = append(g.Neighbors, gnode{Name: x, Theme: t})}}}}
		out = append(out, g)}; return out}
alias, links, _ := q.nexusData(name)
if d, i := q.inclLists(name); len(d)+len(i) > 0 {links["Transcl"] = [2][]string{d, i}}
center, _, _ := mk(name)
if sys {center = gnode{Name: conceptName(path, ""), Color: setting(path, "Color")}; if q.iconFile(name, true) != "" {center.Icon = "/api/icon?sys=1&name=" + name}}
center.Neighbors = resolve(alias, "", false)
spec := map[string]string{"nw": "Radix", "wt": "Attrib", "sw": "Taxon", "nr": "Preposit"}
for a, k := range map[string]string{"nw": "N-west", "wt": "West", "sw": "S-west", "nr": "Nord"} {if t := graphType(setting(path, k)); t != "" {spec[a] = t}}
themes := strings.EqualFold(setting(path, "Nord"), "Themes")
if themes {spec["nr"] = "Themes"}
out := map[string]any{"found": true, "center": center, "codes": graphCodes, "graph": settingList(path, "Graph"), "list": settingList(path, "List"),
	"nwType": spec["nw"], "wtType": spec["wt"], "swType": spec["sw"], "nrType": spec["nr"]}
pair := map[string]string{"nw": "ne", "wt": "et", "sw": "se", "nr": "st"}
used := map[string]bool{}
for a, t := range spec {if t == "Themes" {continue}; s := links[t]; out[a], out[pair[a]] = resolve(s[1], t, false), resolve(s[0], t, true); used[t] = true}
if themes {out["nr"], out["st"] = q.themeNodes(path)}
var extra []map[string]any
for _, t := range graphTypes {
	if used[t] {continue}
	s := links[t]
	d, i := resolve(s[0], t, true), resolve(s[1], t, false)
	if len(d)+len(i) > 0 {extra = append(extra, map[string]any{"type": t, "direct": d, "inverse": i})}}
out["extra"] = extra
if p := q.conceptPath(name); strings.HasPrefix(p, filepath.Join(q.dir, "lexic", "radix")) {out["dialects"] = q.dialects(p)}; return out }
// syncAlias: группа синонимов — правило (кто входит в группу, кто выбывает, у каждого в Alias все остальные) — системный фрейм Synom;
// ему — имена как набраны: концепт ли (имя файла) и его Alias, на два шага синонимов; запись — здесь, контекст участников заново, у frame его задаёт текущая предикация
func (q *Medium) syncAlias(frame string, old, now []string) error {
exist := q.conceptPath
f := conceptName(q.conceptFile(frame), "")
seen, rows := map[string]bool{}, format.Value{Kind: format.Array, Items: []format.Value{}}
var row func(n string, deep int)
row = func(n string, deep int) {
	if seen[n] {return}
	seen[n] = true
	c, as := format.Value{Kind: format.Literal, Text: "@none"}, []string(nil)
	if p := exist(n); p != "" {c = format.Value{Kind: format.String, Text: conceptName(p, "")}; as = readLink(p, "Alias")}
	rows.Items = append(rows.Items, format.Value{Kind: format.Array, Items: []format.Value{{Kind: format.String, Text: n}, c, strList(as)}})
	if deep > 0 {for _, a := range as {row(a, deep-1)}}}
for _, n := range append(append([]string{f}, old...), now...) {row(n, 2)}
v, err := q.core.Invoke("Synom", []format.Value{{Kind: format.String, Text: f}, strList(old), strList(now), rows}, q.cenv)
if err != nil {return err}
put := func(n string, as []string) error {
	v := listBlock(as)
	if err := q.writeParam(exist(n), "Alias", []format.Value{v}); err != nil || format.SameTerm(n, frame) {return err}
	on := q.in.OnParam
	q.in.OnParam = nil
	defer func() {q.in.OnParam = on}()
	_, err := q.in.Run(n+".Alias : "+format.Canon([]format.Value{v}), q.env); return err}
for _, x := range v.Items {
	if len(x.Items) != 2 {continue}
	var as []string
	for _, y := range x.Items[1].Items {as = append(as, y.Text)}
	if err := put(x.Items[0].Text, as); err != nil {return err}}; return nil }
// tokens: слова имени для нечёткого поиска — системный фрейм Verb (строчными, разделители — пробел, «-», «_»); Verb не ответил — слов нет (в журнал)
func (q *Medium) tokens(s string) format.Value {
v, err := q.core.Invoke("Verb", []format.Value{{Kind: format.String, Text: s}}, q.cenv)
if err != nil || v.Kind != format.Array {log.Printf("Verb %q: %v", s, err); return format.Value{Kind: format.Array}}; return v }
// overlap: слова совпадают по первым deep литерам, слово короче deep — только целиком (как wordEq, lense.js) — системный фрейм Concord (с Analog);
// a, b — списки списков слов (tokens); Concord не ответил — нет (в журнал)
func (q *Medium) overlap(a, b format.Value, deep int) bool {
v, err := q.core.Invoke("Concord", []format.Value{a, b, {Kind: format.Integer, Text: strconv.Itoa(deep)}}, q.cenv)
if err != nil {log.Printf("Concord: %v", err); return false}; return v.Kind == format.Literal && v.Text == "@true" }
// nameTokens: слова имени концепта и его синонимов — список списков
func (q *Medium) nameTokens(p string) format.Value {
out := format.Value{Kind: format.Array, Items: []format.Value{q.tokens(conceptName(p, ""))}}
as := readLink(p, "Alias")
for _, a := range as {out.Items = append(out.Items, q.tokens(a))}; return out }
// themeNodes: темы на оси север–юг — север: слово названия совпадает со словом имени концепта
// юг: в теме концепты с совпадающими именами (соседи темы); глубина Deep (3), своя тема — нет
func (q *Medium) themeNodes(path string) ([]gnode, []gnode) {
deep := 3
if d, err := strconv.Atoi(setting(path, "Deep")); err == nil && d > 0 {deep = d}
me := q.nameTokens(path)
ts, _ := q.themes()
north, south := []gnode{}, []gnode{}
for _, t := range ts {
	if t == q.theme {continue}
	icon := ""
	if q.themeIcon(t) != "" {icon = "/api/themeicon?name=" + t}
	if q.overlap(format.Value{Kind: format.Array, Items: []format.Value{q.tokens(t)}}, me, deep) {north = append(north, gnode{Name: t, Icon: icon, Type: "theme"})}
	var hits []gnode
	for _, p := range themeIndex(filepath.Join(q.themaRoot(), t)) {if q.overlap(q.nameTokens(p), me, deep) {hits = append(hits, gnode{Name: conceptName(p, ""), Theme: t})}}
	sort.Slice(hits, func(i, j int) bool {return q.aLess(hits[i].Name, hits[j].Name)})
	if len(hits) > 0 {south = append(south, gnode{Name: t, Icon: icon, Type: "theme", Neighbors: hits})}}; return north, south }
// dialects: корень p и его синонимы — концепты каждого корня (обратный Radix) по темам, где есть их концепт; тема "" — концепта нет нигде
func (q *Medium) dialects(p string) []map[string]any {
ts, _ := q.themes()
idx := map[string]map[string]string{}
for _, t := range ts {idx[t] = conceptIndex(filepath.Join(q.themaRoot(), t))}
roots := []string{conceptName(p, "")}
as := readLink(p, "Alias")
for _, a := range as {if strings.HasPrefix(q.conceptPath(a), filepath.Join(q.dir, "lexic", "radix")) && !has(roots, a) {roots = append(roots, a)}}
var out []map[string]any
for _, r := range roots {
	cs := q.rootInv(r)
	var nodes []gnode
	for _, w := range cs {
		n := 0
		for _, t := range ts {if c, ok := idx[t][strings.ToLower(w)]; ok && format.SameTerm(c, w) {nodes = append(nodes, gnode{Name: w, Theme: t}); n++}}
		if n == 0 {nodes = append(nodes, gnode{Name: w})}}
	out = append(out, map[string]any{"root": r, "concepts": nodes})}; return out }
