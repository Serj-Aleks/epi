// epi/script/infra/lense.go
package main
import ("fmt"; "log"; "path/filepath"; "slices"; "sort"; "strconv"; "strings"; "epi/script/arca"; "epi/script/disp"; "epi/script/format")
// данные линз карточки: таксоны, дочерние, процесс и ситуации, словари, алфавит темы
// taxa: таксоны темы — концепты с параметром Rank, имя, цвет, картинка, в алфавите темы
func (q *Medium) taxa() []map[string]string {
out := []map[string]string{}
for _, p := range q.cidx {
	if setting(p, "Rank") == "" {continue}
	n := disp.ConceptName(p, "")
	t := map[string]string{"name": n, "color": setting(p, "Color")}
	if q.iconFile(n, false) != "" {t["icon"] = "/api/icon?name=" + n}
	out = append(out, t)}
sort.Slice(out, func(i, j int) bool {return q.aLess(out[i]["name"], out[j]["name"])}); return out }
// children: дочерние концепта — обратный список Taxon, только существующие, в алфавите темы; taxon — дочерний сам таксон (задан Rank);
// tabs — порядок вкладок: сначала по I-sort — системный фрейм Dispos, остальные в алфавите темы
func (q *Medium) children(name string, tabs bool) []map[string]any {
p := q.conceptPath(name)
if p == "" {return []map[string]any{}}
inv := q.invOf("Taxon", disp.ConceptName(p, ""))
out := []map[string]any{}
for _, n := range inv {if c := q.conceptPath(n); c != "" {out = append(out, map[string]any{"name": disp.ConceptName(c, ""), "taxon": setting(c, "Rank") != ""})}}
sort.SliceStable(out, func(i, j int) bool {return q.aLess(out[i]["name"].(string), out[j]["name"].(string))})
if !tabs {return out}
ns, by := []string{}, map[string]map[string]any{}
for _, c := range out {n := c["name"].(string); ns = append(ns, n); by[n] = c}
v, err := q.core.Invoke("Dispos", []format.Value{strList(ns), strList(settingList(p, "I-sort"))}, q.cenv)
if err != nil {log.Printf("Dispos: %v", err); return out}
res := []map[string]any{}
for _, x := range v.Items {if c := by[x.Text]; c != nil {res = append(res, c)}}; return res }
// process: ситуации процесса — модели «номер / объект препозиция объект» концепта и концептов I-process (SitusRows), по номеру — системный фрейм Prcdnt;
// строка — номер, три имени, есть ли концепт, его синонимы
func (q *Medium) process(name string) []map[string]any {
p := q.cidx[strings.ToLower(name)]
out := []map[string]any{}
if p == "" || setting(p, "Process") == "" && len(settingList(p, "Process")) == 0 {return out}
paths := []string{p}
for _, n := range settingList(p, "I-process") {if x := q.cidx[strings.ToLower(n)]; x != "" {paths = append(paths, x)}}
cell := func(n string) map[string]any {
	c := map[string]any{"name": n, "exists": false}
	if x := q.conceptPath(n); x != "" {
		c["name"], c["exists"] = disp.ConceptName(x, ""), true
		as := disp.ReadLink(x, "Alias")
		var ok []string
		for _, a := range as {if y := q.conceptPath(a); y != "" {ok = append(ok, disp.ConceptName(y, ""))}}
		c["alias"] = ok}; return c}
rows := format.Value{Kind: format.Array, Items: []format.Value{}}
for _, cp := range paths {
	ms, _, err := readModelsAt(cp)
	if err != nil {continue}
	for _, r := range disp.SitusRows(ms) {rows.Items = append(rows.Items, strList(r[:]))}}
v, err := q.core.Invoke("Prcdnt", []format.Value{rows}, q.cenv)
if err != nil {log.Printf("Prcdnt: %v", err); return out}
for _, r := range v.Items {if len(r.Items) == 4 {out = append(out, map[string]any{"key": r.Items[0].Text, "a": cell(r.Items[1].Text), "p": cell(r.Items[2].Text), "b": cell(r.Items[3].Text)})}}; return out }
// litKey: ключ литерального порядка имени — системный фрейм Lord (места литер в алфавите темы Alphabetum; пробел, «-», «,» — раньше всех, вне алфавита — в конце); ключ запоминается до обновления sdict
func (q *Medium) litKey(s string) []int {
if k, ok := q.lords[s]; ok {return k}
v, err := q.core.Invoke("Lord", []format.Value{{Kind: format.String, Text: s}}, q.cenv)
if err != nil {log.Printf("Lord %q: %v", s, err)}
k := []int{}
for _, x := range v.Items {n, _ := strconv.Atoi(x.Text); k = append(k, n)}
if q.lords == nil {q.lords = map[string][]int{}}
q.lords[s] = k; return k }
// aLess: a раньше b в литеральном порядке темы — по ключам Lord
func (q *Medium) aLess(a, b string) bool {return slices.Compare(q.litKey(a), q.litKey(b)) < 0 }
// dict: словари концепта — концепты из его Defs, словарь — json-спутник «термин : определение» или «термин : [ определения ]» — системный фрейм Lemma
// (длинные термины раньше); Deep — первые литеры слова для нечёткого поиска (по умолчанию 3)
func (q *Medium) dict(name string) map[string]any {
p := q.conceptPath(name)
out := map[string]any{"deep": 3, "terms": []map[string]string{}}
if p == "" {return out}
if d, err := strconv.Atoi(setting(p, "Deep")); err == nil && d > 0 {out["deep"] = d}
l := format.Value{Kind: format.Array, Items: []format.Value{}}
for _, n := range settingList(p, "Defs") {if dp := q.conceptPath(n); dp != "" {l.Items = append(l.Items, strList([]string{q.satJson(dp), disp.ConceptName(dp, "")}))}}
v, err := q.core.Invoke("Lemma", []format.Value{l}, q.cenv)
if err != nil {log.Printf("Lemma: %v", err); return out}
terms := []map[string]string{}
for _, r := range v.Items {if len(r.Items) == 3 {terms = append(terms, map[string]string{"term": r.Items[0].Text, "def": r.Items[1].Text, "dict": r.Items[2].Text})}}
out["terms"] = terms; return out }
// situation: новая ситуация «a p b» — модель концепта name «l- номер» / «r- a p b», номер на единицу больше наибольшего в теме
func (q *Medium) situation(name, a, p, b string) error {
cp := q.cidx[strings.ToLower(name)]
if cp == "" {return fmt.Errorf("концепта %s в теме нет", name)}
if a == "" || p == "" || b == "" || strings.ContainsAny(a+p+b, " \t") {return fmt.Errorf("ситуация — три терма: объект, препозиция, объект")}
if vs, err := format.Parse(a + " " + p + " " + b); err != nil || len(vs) != 3 {return fmt.Errorf("ситуация — три терма: объект, препозиция, объект")}
next := 1
for _, x := range q.cidx {
	ms, _, err := readModelsAt(x)
	if err != nil {continue}
	for _, r := range disp.SitusRows(ms) {if n, err := strconv.Atoi(r[0]); err == nil && n >= next {next = n + 1}}}
ms, legacy, err := readModelsAt(cp)
if err != nil {return err}
return q.writeModels(cp, append(ms, disp.Model{L: strconv.Itoa(next), R: a + " " + p + " " + b}), legacy) }
// params: имена параметров для подбора в ⊞ — системные и те, что уже есть в концептах темы, в алфавите
func (q *Medium) params() []string {
seen, out := map[string]bool{}, []string{}
add := func(k string) {if l := strings.ToLower(k); !seen[l] {seen[l] = true; out = append(out, k)}}
for _, k := range sysParams {add(k)}
for _, p := range q.cidx {if b, err := arca.Read(p); err == nil {ls, _ := disp.ConceptLines(b); for _, l := range ls {if disp.IsParam(l) {add(disp.LineKey(l))}}}}
sort.Slice(out, func(i, j int) bool {return strings.ToLower(out[i]) < strings.ToLower(out[j])}); return out }
// paramValues: для ⊞ — системный фрейм Spectr: допустимые значения параметров (параметр → варианты) и Plura — параметры-списки
func (q *Medium) paramValues() map[string]any {
vals := map[string][]string{}
p := q.sdictFile("Spectr")
out := map[string]any{"values": vals, "plura": settingList(p, "Plura")}
b, err := arca.Read(p)
if err != nil {return out}
ls, _ := disp.ConceptLines(b)
for _, l := range ls {if k := disp.LineKey(l); disp.IsParam(l) && !format.SameTerm(k, "Plura") {vals[k] = settingList(p, k)}}; return out }
// corpus: тело концепта в песочнице — контекст темы заново, без записи, вопросов и протокола; строки тела по порядку; sys — системный фрейм: контекст только из sdict
// с интерпретацией (у определения «Ф.П : …» — значение Ф.П после него) и итог — интерпретация фрейма по имени;
// in — роли входа (In) со значениями по умолчанию; args — значения ролей из линзы (вместо умолчаний, только в песочнице);
// у роли нет значения — строки тела не вычисляются, итог — ошибка вызова с подсказкой; путь выполнения: условие ложно — «ложь — дальше»,
// истинно — значение строки, строки после неё — «не выполняется»
func (q *Medium) corpus(name string, args map[string]string, sys bool) map[string]any {
p := q.pathOf(name, sys)
if p == "" {return map[string]any{"error": "концепта " + name + " нет"}}
b, err := arca.Read(p)
if err != nil {return map[string]any{"error": err.Error()}}
lines, err := disp.ConceptLines(b)
if err != nil {return map[string]any{"error": err.Error()}}
body, err := bodyLines(p, disp.ConceptName(p, ""))
if err != nil {return map[string]any{"error": err.Error()}}
out := map[string]any{"name": disp.ConceptName(p, "")}
if len(body) == 0 {return out}
env, un, oa := q.env, q.in.Unknown, q.in.OnPrepDef
defer func() {q.env, q.in.Unknown, q.in.OnPrepDef = env, un, oa}()
on, of, ak := q.in.OnParam, q.in.OnFrame, q.in.Ask
fresh := func() error {q.in.OnPrepDef = nil; q.env = disp.NewEnv(nil)
	var err error
	if sys {err = q.loadConceptsIn(q.in, q.env, filepath.Join(q.dir, "sdict"))} else if err = q.loadPrepDefs(); err == nil {err = q.loadConcepts()}
	q.in.OnParam, q.in.OnFrame, q.in.Ask = nil, nil, nil
	for k, v := range args {if err == nil && strings.TrimSpace(v) != "" && k != "" && !strings.ContainsAny(k, " .:[]{}()") {_, err = q.in.Run(out["name"].(string)+"."+k+" : "+v, q.env)}}; return err}
defer func() {q.in.OnParam, q.in.OnFrame, q.in.Ask = on, of, ak}()
if sys {orig := q.in; q.in = disp.New(limit, func(string) bool { return false }); defer func() {q.in = orig}()}
show := func(v format.Value, err error) (string, bool) {if err != nil {return err.Error(), true}; return format.Canon([]format.Value{v}), false}
if err := fresh(); err != nil {out["error"] = err.Error(); return out}
var ins []map[string]any
for _, l := range lines {if disp.IsParam(l) && format.SameTerm(disp.LineKey(l), "In") {if vs, err := format.Parse(strings.TrimSpace(l[strings.Index(l, ":")+1:])); err == nil {for _, r := range format.Names(vs) {s, bad := show(q.in.Run(out["name"].(string)+"."+r, q.env)); ins = append(ins, map[string]any{"text": r, "value": s, "error": bad})}}}}
out["in"] = ins
miss := false
for _, r := range ins {if r["value"] == "@none" {r["value"], r["error"], miss = "нет значения — введите", true, true}}
var rows []map[string]any
done := false
for _, l := range body {
	if miss || done {v := ""; if done {v = "не выполняется"}; rows = append(rows, map[string]any{"text": l, "value": v, "error": false, "skip": done}); continue}
	if left, ok := implLeft(l); ok {
		f, err := q.in.Run(left, q.env)
		if err == nil && f.Kind == format.Literal && f.Text == "@false" {rows = append(rows, map[string]any{"text": l, "value": "ложь — дальше", "error": false, "skip": true}); continue}
		if err != nil || f.Kind != format.Literal || f.Text != "@true" {s, _ := show(f, err); if err == nil {s = "условие дало не флаг: " + s}; rows = append(rows, map[string]any{"text": l, "value": s, "error": true}); continue}
		done = true}
	v, err := q.in.Run(l, q.env)
	if k, _, ok := strings.Cut(l, " : "); ok && err == nil && strings.Contains(k, ".") && !strings.ContainsAny(k, " ([{") {v, err = q.in.Run(k, q.env)}
	s, bad := show(v, err)
	rows = append(rows, map[string]any{"text": l, "value": s, "error": bad})}
out["lines"] = rows
if err := fresh(); err != nil {out["error"] = err.Error(); return out}
s, bad := show(q.in.Run(out["name"].(string), q.env))
out["result"], out["rerror"] = s, bad; return out }
// implLeft: левый слот импликации «A -> B» — до «->» вне скобок и строк; ok — строка импликация
func implLeft(l string) (string, bool) {
depth, str := 0, false
for i := 0; i < len(l); i++ {
	switch c := l[i]; {
	case c == '"': str = !str
	case str:
	case c == '(' || c == '[' || c == '{': depth++
	case c == ')' || c == ']' || c == '}': depth--
	case depth == 0 && strings.HasPrefix(l[i:], " -> "): return strings.TrimSpace(l[:i]), true}}; return "", false }
