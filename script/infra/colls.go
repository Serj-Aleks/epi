// epi/script/infra/colls.go
package main
import ("fmt"; "os"; "path/filepath"; "sort"; "strconv"; "strings"; "epi/script/arca"; "epi/script/disp"; "epi/script/format")
// Collis — коллизии имён по всей системе (metr Collis)
// metrCollis: metr Collis — коллизии имён по всей системе: темы, sdict, корни lexic/radix, препозиции (определения lexic/preposit и интерпретаторы);
// группы (имя — в одной, по старшинству): препозиция — имя совпало с препозицией, определение lexic/preposit — с препозицией ядра (перекрывает её); регистр — имена, разные только регистром; места — одно имя в нескольких местах;
// алиас — Alias концепта совпал с именем другого (не из его группы синонимов — в группе у каждого в Alias все остальные, syncAlias; не имя концепта своей темы — оно в группе места); фрейм sdict с Prepos — имя строчными, как препозиция; сам он — не коллизия своей препозиции;
// без места — сводка: число по группам и по парам мест; место (тема, sdict, radix, lexic, интерпретатор) — коллизии с ним подробно
func (q *Medium) metrCollis(place string) format.Value {
names, prep, lex := map[string][]collisHit{}, map[string]string{}, map[string]bool{}
add := func(n, pl string) {k := strings.ToLower(n); for _, h := range names[k] {if h.name == n && h.place == pl {return}}; names[k] = append(names[k], collisHit{n, pl})}
ts, _ := q.themes()
var al [][3]string
grp, own := map[string]bool{}, map[string]bool{} // тема/концепт/алиас — группа синонимов (syncAlias); тема/имя — концепт темы
for _, t := range ts {
	for _, p := range arca.ThemeIndex(filepath.Join(q.themaRoot(), t)) {
		n := disp.ConceptName(p, "")
		add(n, t); own[t+"/"+strings.ToLower(n)] = true
		for _, a := range disp.ReadLink(p, "Alias") {al = append(al, [3]string{a, n, t}); grp[t+"/"+strings.ToLower(n)+"/"+strings.ToLower(a)] = true}}}
term := func(s string) format.Value {return format.Value{Kind: format.Term, Text: s}}
list := func(vs ...format.Value) format.Value {return format.Value{Kind: format.Array, Items: vs}}
var its []collisItem
arca.Walk(filepath.Join(q.dir, "sdict"), func(p string, d os.DirEntry, err error) error {
	if err != nil || d.IsDir() || !strings.HasSuffix(p, ".uic") {return nil}
	if len(disp.ReadLink(p, "Prepos")) > 0 {add(strings.TrimSuffix(d.Name(), ".uic"), "sdict")} else {add(q.sdictName(p), "sdict")}; return nil})
arca.Walk(filepath.Join(q.dir, "lexic", "radix"), func(p string, d os.DirEntry, err error) error {if err == nil && !d.IsDir() && strings.HasSuffix(p, ".uic") {add(disp.ConceptName(p, ""), "radix")}; return nil})
arca.Walk(filepath.Join(q.dir, "lexic", "preposit"), func(p string, d os.DirEntry, err error) error {if err == nil && !d.IsDir() && strings.HasSuffix(p, ".epi") {k := strings.ToLower(strings.TrimSuffix(d.Name(), ".epi")); prep[k], lex[k] = "lexic", true}; return nil})
for _, f := range q.in.Frames {for k := range f.Kernel {prep[strings.ToLower(k)] = f.Name}}
for k := range q.in.Raw {prep[strings.ToLower(k)] = "infra"}
for _, f := range q.in.Frames {for k := range f.Kernel {if k = strings.ToLower(k); lex[k] {its = append(its, collisItem{"препозиция", list(term(k), list(list(term(k), term("lexic"))), list(term(k), term(f.Name))), []string{"lexic", f.Name}}); lex[k] = false}}}
for k := range q.in.Raw {if k = strings.ToLower(k); lex[k] {its = append(its, collisItem{"препозиция", list(term(k), list(list(term(k), term("lexic"))), list(term(k), term("infra"))), []string{"lexic", "infra"}}); lex[k] = false}}
ks := make([]string, 0, len(names))
for k := range names {ks = append(ks, k)}
sort.Strings(ks)
for _, k := range ks {
	hs := names[k]
	where, same, decl, pls := list(), true, 0, []string{}
	for _, h := range hs {
		where.Items = append(where.Items, list(term(h.name), term(h.place))); pls = append(pls, h.place)
		if h.name != hs[0].name {same = false}
		if h.place == "sdict" && h.name == k {decl++}}
	switch p, ok := prep[k]; {
	case ok && decl == len(hs):
	case ok: its = append(its, collisItem{"препозиция", list(term(hs[0].name), where, list(term(k), term(p))), append(pls, p)})
	case len(hs) > 1 && !same: its = append(its, collisItem{"регистр", list(term(hs[0].name), where), pls})
	case len(hs) > 1: its = append(its, collisItem{"места", list(term(hs[0].name), where), pls})}}
sort.Slice(al, func(i, j int) bool {return al[i][0] < al[j][0]})
for _, a := range al {
	for _, h := range names[strings.ToLower(a[0])] {
		if strings.EqualFold(h.name, a[1]) || grp[a[2]+"/"+strings.ToLower(h.name)+"/"+strings.ToLower(a[1])] || own[a[2]+"/"+strings.ToLower(a[0])] {continue}
		its = append(its, collisItem{"алиас", list(term(a[1]+".Alias"), term(a[0]), term(a[2]), list(term(h.name), term(h.place))), []string{a[2], h.place}})}}
groups := []string{"препозиция", "регистр", "места", "алиас"}
if place != "" {
	out, n := list(), 0
	for _, g := range groups {
		gv := list(term(g))
		for _, it := range its {if it.group == g && collisIn(it.places, place) {gv.Items = append(gv.Items, it.val); n++}}
		out.Items = append(out.Items, gv)}
	out.Items = append([]format.Value{{Kind: format.String, Text: fmt.Sprintf("коллизий с %s %d", place, n)}}, out.Items...); return out}
cnt, pairs := map[string]int{}, map[[2]string]int{}
for _, it := range its {
	cnt[it.group]++
	u := map[string]bool{}
	var ps []string
	for _, p := range it.places {if !u[p] {u[p] = true; ps = append(ps, p)}}
	sort.Strings(ps)
	if len(ps) == 1 {pairs[[2]string{ps[0], ps[0]}]++}
	for i := range ps {for j := i + 1; j < len(ps); j++ {pairs[[2]string{ps[i], ps[j]}]++}}}
out := list(format.Value{Kind: format.String, Text: fmt.Sprintf("коллизий %d; подробно — metr [ Collis Место ]", len(its))})
for _, g := range groups {out.Items = append(out.Items, list(term(g), format.Value{Kind: format.Integer, Text: strconv.Itoa(cnt[g])}))}
pk := make([][2]string, 0, len(pairs))
for p := range pairs {pk = append(pk, p)}
sort.Slice(pk, func(i, j int) bool {if pairs[pk[i]] != pairs[pk[j]] {return pairs[pk[i]] > pairs[pk[j]]}; return pk[i][0]+pk[i][1] < pk[j][0]+pk[j][1]})
pv := list(term("пары"))
for _, p := range pk {pv.Items = append(pv.Items, list(term(p[0]), term(p[1]), format.Value{Kind: format.Integer, Text: strconv.Itoa(pairs[p])}))}
out.Items = append(out.Items, pv); return out }
// collisIn: место place среди мест коллизии (регистр не важен)
func collisIn(ps []string, place string) bool {for _, p := range ps {if strings.EqualFold(p, place) {return true}}; return false }
