// epi/script/infra/metrx.go
package main
import ("fmt"; "os"; "path/filepath"; "sort"; "strconv"; "strings"; "unicode"; "unicode/utf8"; "epi/script/arca"; "epi/script/disp"; "epi/script/format")
// Metrix — счётчики над корпусом: единица, корпус, эквивалентность, мера (тема CONCEPTS); вычисляются по запросу, не хранятся
// metr: metr Тема | metr Концепт — семантическая частотность: токены спутников md и html (Lexis), приведённые к концептам темы по имени и Alias (conceptIndex);
// metr [ Тема Radix ] — термы склеены по корням (Radix концепта; у нескольких корней — каждому; без Radix — терм как есть);
// metr [ Тема Radix Nomen ] — корпус — сами концепты: продуктивность корня — сколько концептов на нём построено (без Radix — не считаются);
// metr [ Тема Nexus ] — оси графа в теме, metr [ Концепт Nexus ] — похожие концепты (metrNexus);
// metr [ Тема Trans ] — вход транслятора из сеансов темы (metrTrans);
// metr [ Тема Seans ] — переходы между типами соседних предикаций в сеансах темы (metrSeans);
// metr Collis — коллизии имён, сводка; metr [ Collis Место ] — коллизии с местом подробно (metrCollis);
// ответ — покрытие (доля токенов, приведённых к концептам) и [ Терм частота концептов ] по убыванию частоты; у концепта — [ Терм частота ]; текстов нет — сказано
func (q *Medium) metr(arg format.Value) (format.Value, bool) {
radix, nomen, nexus, tr, se := false, false, false, false, false
if arg.Kind == format.Array && len(arg.Items) == 2 && arg.Items[0].Kind == format.Term && format.SameTerm(arg.Items[0].Text, "Collis") && arg.Items[1].Kind == format.Term {return q.metrCollis(arg.Items[1].Text), true}
if arg.Kind == format.Array && len(arg.Items) > 1 {
	for _, o := range arg.Items[1:] {
		switch {
		case o.Kind == format.Term && format.SameTerm(o.Text, "Radix"): radix = true
		case o.Kind == format.Term && format.SameTerm(o.Text, "Nomen"): nomen = true
		case o.Kind == format.Term && format.SameTerm(o.Text, "Nexus"): nexus = true
		case o.Kind == format.Term && format.SameTerm(o.Text, "Trans"): tr = true
		case o.Kind == format.Term && format.SameTerm(o.Text, "Seans"): se = true
		default: q.in.RawErr = fmt.Errorf("metr [ Тема Radix ], metr [ Тема Radix Nomen ], metr [ Тема Nexus ], metr [ Тема Trans ] или metr [ Тема Seans ] — склейка Radix, корпус Nomen, структура Nexus, вход транслятора Trans, переходы Seans"); return format.Value{}, false}}
	if nomen && !radix {q.in.RawErr = fmt.Errorf("Nomen — с Radix: metr [ Тема Radix Nomen ]"); return format.Value{}, false}
	if nexus && (radix || nomen) {q.in.RawErr = fmt.Errorf("Nexus — без Radix и Nomen: metr [ Тема Nexus ]"); return format.Value{}, false}
	if tr && (radix || nomen || nexus) {q.in.RawErr = fmt.Errorf("Trans — один: metr [ Тема Trans ]"); return format.Value{}, false}
	if se && (radix || nomen || nexus || tr) {q.in.RawErr = fmt.Errorf("Seans — один: metr [ Тема Seans ]"); return format.Value{}, false}
	arg = arg.Items[0]}
if arg.Kind != format.Term {q.in.RawErr = fmt.Errorf("metr Тема, metr Концепт или metr [ Тема Radix ] — имя"); return format.Value{}, false}
if format.SameTerm(arg.Text, "Collis") && !radix {return q.metrCollis(""), true}
root, one := filepath.Join(q.themaRoot(), arg.Text), ""
if st, err := arca.Info(root); err != nil || !st.IsDir() {
	if q.theme == "" || q.cidx[strings.ToLower(arg.Text)] == "" {q.in.RawErr = fmt.Errorf("%s — ни тема, ни концепт текущей темы", arg.Text); return format.Value{}, false}
	root, one = q.themaDir(), q.cidx[strings.ToLower(arg.Text)]}
if nexus {return q.metrNexus(root, one), true}
if tr && one != "" {q.in.RawErr = fmt.Errorf("Trans — по теме: metr [ Тема Trans ]"); return format.Value{}, false}
if tr {return q.metrTrans(root), true}
if se && one != "" {q.in.RawErr = fmt.Errorf("Seans — по теме: metr [ Тема Seans ]"); return format.Value{}, false}
if se {return q.metrSeans(root), true}
idx, paths, roots := conceptIndex(root), arca.ThemeIndex(root), map[string][]string{}
units := func(n string) []string {
	if !radix {return []string{n}}
	rs, ok := roots[n]
	if !ok {if rs = disp.ReadLink(paths[strings.ToLower(n)], "Radix"); len(rs) == 0 && !nomen {rs = []string{n}}; roots[n] = rs}; return rs }
freq, docs := map[string]int{}, map[string]int{}
all, hit := 0, 0
count := func(path string) {
	if nomen {
		all++
		rs := units(disp.ConceptName(path, ""))
		if len(rs) > 0 {hit++}
		for _, u := range rs {freq[u]++}; return}
	seen := map[string]bool{}
	for _, ext := range []string{".md", ".html"} {
		b, err := arca.Read(strings.TrimSuffix(path, ".uic") + ext)
		if err != nil {continue}
		for _, w := range q.transTokens(string(b)) {
			if r, _ := utf8.DecodeRuneInString(w); !unicode.IsLetter(r) {continue}
			all++
			n, ok := idx[strings.ToLower(w)]
			if !ok {continue}
			hit++
			for _, u := range units(n) {freq[u]++; if !seen[u] {seen[u] = true; docs[u]++}}}}}
if one != "" {count(one)} else {arca.Walk(root, func(path string, d os.DirEntry, err error) error {
	if err != nil {return nil}
	if d.IsDir() && d.Name() == "prtcl" {return filepath.SkipDir}
	if !d.IsDir() && strings.HasSuffix(path, ".uic") {count(path)}; return nil})}
ns := make([]string, 0, len(freq))
for n := range freq {ns = append(ns, n)}
sort.Slice(ns, func(i, j int) bool {if freq[ns[i]] != freq[ns[j]] {return freq[ns[i]] > freq[ns[j]]}; return ns[i] < ns[j]})
pct := 0
if all > 0 {pct = hit * 100 / all}
head := fmt.Sprintf("покрытие %d %% (%d из %d)", pct, hit, all)
switch {
case nomen: head = fmt.Sprintf("концептов %d, с Radix %d, корней %d", all, hit, len(ns))
case all == 0 && one != "": head = "у концепта нет текстов в спутниках md и html — корпус пуст"
case all == 0: head = "в спутниках md и html темы нет текстов — корпус пуст; корни по концептам — metr [ " + arg.Text + " Radix Nomen ]"}
out := format.Value{Kind: format.Array, Items: []format.Value{{Kind: format.String, Text: head}}}
for _, n := range ns {
	row := []format.Value{{Kind: format.Term, Text: n}, {Kind: format.Integer, Text: strconv.Itoa(freq[n])}}
	if one == "" && !nomen {row = append(row, format.Value{Kind: format.Integer, Text: strconv.Itoa(docs[n])})}
	out.Items = append(out.Items, format.Value{Kind: format.Array, Items: row})}; return out, true }
// metrCollis: metr Collis — коллизии имён по всей системе: темы, sdict, корни lexic/radix, препозиции (алиасы lexic/preposit и интерпретаторы);
// группы (имя — в одной, по старшинству): препозиция — имя совпало с препозицией, алиас lexic/preposit — с препозицией ядра (перекрывает её); регистр — имена, разные только регистром; места — одно имя в нескольких местах;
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
// metrNexus: структурная матрица «концепт × (ось, значение)» по осям графа (graphTypes; прямые списки, Transcl — вычисленный);
// тема (one пусто) — по оси: концептов со значениями, разных значений, частые значения; концепт one — похожие концепты темы:
// доля общих пар среди всех пар обоих (Шрейдер — сходство относительно основания) и общих по каждой оси
func (q *Medium) metrNexus(root, one string) format.Value {
term := func(s string) format.Value {return format.Value{Kind: format.Term, Text: s}}
num := func(n int) format.Value {return format.Value{Kind: format.Integer, Text: strconv.Itoa(n)}}
list := func(vs ...format.Value) format.Value {return format.Value{Kind: format.Array, Items: vs}}
pairs, show := map[string]map[string]bool{}, map[string]string{}
var cs []string
arca.Walk(root, func(p string, d os.DirEntry, err error) error {
	if err != nil {return nil}
	if d.IsDir() && d.Name() == "prtcl" {return filepath.SkipDir}
	if d.IsDir() || !strings.HasSuffix(p, ".uic") {return nil}
	ps := map[string]bool{}
	for _, ax := range graphTypes {
		vs := q.transcl(p)
		if ax != "Transcl" {vs = disp.ReadLink(p, ax)}
		for _, v := range vs {k := ax + "\x00" + strings.ToLower(v); ps[k] = true; if show[k] == "" {show[k] = v}}}
	pairs[p] = ps; cs = append(cs, p); return nil})
sort.Strings(cs)
if one == "" {
	out := list(format.Value{Kind: format.String, Text: fmt.Sprintf("концептов %d", len(cs))})
	for _, ax := range graphTypes {
		has, fr := 0, map[string]int{}
		for _, p := range cs {
			got := false
			for k := range pairs[p] {if strings.HasPrefix(k, ax+"\x00") {fr[k]++; got = true}}
			if got {has++}}
		ks := make([]string, 0, len(fr))
		for k := range fr {ks = append(ks, k)}
		sort.Slice(ks, func(i, j int) bool {if fr[ks[i]] != fr[ks[j]] {return fr[ks[i]] > fr[ks[j]]}; return ks[i] < ks[j]})
		row := list(term(ax), num(has), num(len(ks)))
		for i, k := range ks {if i == 10 {break}; row.Items = append(row.Items, list(term(show[k]), num(fr[k])))}
		out.Items = append(out.Items, row)}; return out}
me := pairs[one]
var ss []nexusSim
for _, p := range cs {
	if p == one {continue}
	n, by := 0, map[string]int{}
	for k := range me {if pairs[p][k] {n++; by[strings.SplitN(k, "\x00", 2)[0]]++}}
	if n == 0 {continue}
	ss = append(ss, nexusSim{p, n * 100 / (len(me) + len(pairs[p]) - n), n, by})}
sort.Slice(ss, func(i, j int) bool {if ss[i].pct != ss[j].pct {return ss[i].pct > ss[j].pct}; return ss[i].n > ss[j].n})
out := list(format.Value{Kind: format.String, Text: fmt.Sprintf("%s: пар %d, похожих %d", disp.ConceptName(one, ""), len(me), len(ss))})
for i, s := range ss {
	if i == 20 {break}
	row := list(term(disp.ConceptName(s.p, "")), format.Value{Kind: format.String, Text: fmt.Sprintf("%d %%", s.pct)})
	for _, ax := range graphTypes {if s.by[ax] > 0 {row.Items = append(row.Items, list(term(ax), num(s.by[ax])))}}
	out.Items = append(out.Items, row)}; return out }
// metrTrans: вход транслятора — тексты trans "…" из сеансов темы root (prtcl/seans-*.epi), разобранные нынешними словарями (classify);
// ответ — вызовов, токенов, покрытие; распознанное по классам; частые нераспознанные
func (q *Medium) metrTrans(root string) format.Value {
term := func(s string) format.Value {return format.Value{Kind: format.Term, Text: s}}
num := func(n int) format.Value {return format.Value{Kind: format.Integer, Text: strconv.Itoa(n)}}
list := func(vs ...format.Value) format.Value {return format.Value{Kind: format.Array, Items: vs}}
d := dicts{obj: conceptIndex(root)}
calls, all := 0, 0
cls, unk := map[string]int{}, map[string]int{}
es, _ := arca.Catalog(filepath.Join(root, "prtcl"))
for _, e := range es {
	if e.IsDir() || !strings.HasPrefix(e.Name(), "seans-") || !strings.HasSuffix(e.Name(), ".epi") {continue}
	b, err := arca.Read(filepath.Join(root, "prtcl", e.Name()))
	if err != nil {continue}
	for _, vs := range disp.EpiLines(b) {
		if len(vs) == 0 || vs[0].Kind != format.Array || len(vs[0].Items) != 2 || vs[0].Items[0].Text != "trans" || vs[0].Items[1].Kind != format.String {continue}
		calls++
		for _, w := range q.transTokens(vs[0].Items[1].Text) {
			if w == "." {continue}
			all++
			if c, _ := q.classify(w, d); c != "" {cls[c]++} else {unk[strings.ToLower(w)]++}}}}
hit := 0
for _, n := range cls {hit += n}
pct := 0
if all > 0 {pct = hit * 100 / all}
out := list(format.Value{Kind: format.String, Text: fmt.Sprintf("вызовов trans %d, токенов %d, покрытие %d %%", calls, all, pct)})
cl := list(term("распознано"))
for _, c := range []string{"thema", "preposit", "xdict", "defnt", "numer", "number"} {if cls[c] > 0 {cl.Items = append(cl.Items, list(term(c), num(cls[c])))}}
ks := make([]string, 0, len(unk))
for k := range unk {ks = append(ks, k)}
sort.Slice(ks, func(i, j int) bool {if unk[ks[i]] != unk[ks[j]] {return unk[ks[i]] > unk[ks[j]]}; return ks[i] < ks[j]})
un := list(term("нераспознано"), num(len(ks)))
for i, k := range ks {if i == 30 {break}; un.Items = append(un.Items, list(format.Value{Kind: format.String, Text: k}, num(unk[k])))}
out.Items = append(out.Items, cl, un); return out }
// metrSeans: переходы в сеансах темы root (prtcl/seans-*.epi, каждый сеанс отдельно) — между типами соседних предикаций (seansType);
// ответ — сеансов, предикаций, переходов; типы по частоте; переходы «тип → тип» со счётом и долей среди переходов из того же типа (P(следующий | предыдущий))
func (q *Medium) metrSeans(root string) format.Value {
term := func(s string) format.Value {return format.Value{Kind: format.Term, Text: s}}
num := func(n int) format.Value {return format.Value{Kind: format.Integer, Text: strconv.Itoa(n)}}
list := func(vs ...format.Value) format.Value {return format.Value{Kind: format.Array, Items: vs}}
types, from, pair := map[string]int{}, map[string]int{}, map[[2]string]int{}
ss, preds := 0, 0
es, _ := arca.Catalog(filepath.Join(root, "prtcl"))
for _, e := range es {
	if e.IsDir() || !strings.HasPrefix(e.Name(), "seans-") || !strings.HasSuffix(e.Name(), ".epi") {continue}
	b, err := arca.Read(filepath.Join(root, "prtcl", e.Name()))
	if err != nil {continue}
	ss++
	prev := ""
	for _, vs := range disp.EpiLines(b) {
		if len(vs) == 0 {continue}
		t := seansType(vs[0])
		preds++; types[t]++
		if prev != "" {from[prev]++; pair[[2]string{prev, t}]++}
		prev = t}}
tk := make([]string, 0, len(types))
for t := range types {tk = append(tk, t)}
sort.Slice(tk, func(i, j int) bool {if types[tk[i]] != types[tk[j]] {return types[tk[i]] > types[tk[j]]}; return tk[i] < tk[j]})
tv := list(term("типы"))
for i, t := range tk {if i == 20 {break}; tv.Items = append(tv.Items, list(term(t), num(types[t])))}
pk := make([][2]string, 0, len(pair))
n := 0
for p, c := range pair {pk = append(pk, p); n += c}
sort.Slice(pk, func(i, j int) bool {if pair[pk[i]] != pair[pk[j]] {return pair[pk[i]] > pair[pk[j]]}; return pk[i][0]+pk[i][1] < pk[j][0]+pk[j][1]})
pv := list(term("переходы"))
for i, p := range pk {if i == 30 {break}; pv.Items = append(pv.Items, list(term(p[0]), term(p[1]), num(pair[p]), format.Value{Kind: format.String, Text: fmt.Sprintf("%d %%", pair[p]*100/from[p[0]])}))}
return list(format.Value{Kind: format.String, Text: fmt.Sprintf("сеансов %d, предикаций %d, переходов %d", ss, preds, n)}, tv, pv) }
// seansType: тип предикации — по голове: определение (: на верхнем уровне), препозиция (первый терм со строчной или знак), имя (одно имя — открыть концепт, прочесть параметр),
// имя фрейма (первый терм с прописной, с аргументами), иначе значение
func seansType(p format.Value) string {
if p.Kind != format.Array {return "значение"}
for _, v := range p.Items {if v.Kind == format.Op && v.Text == ":" {return "определение"}}
for _, v := range p.Items {
	if v.Kind == format.Op {return v.Text}
	if v.Kind == format.Term {if r, _ := utf8.DecodeRuneInString(v.Text); unicode.IsLower(r) {return v.Text}}}
if len(p.Items) == 1 && (p.Items[0].Kind == format.Term || p.Items[0].Kind == format.Field) {return "имя"}
if len(p.Items) > 0 && (p.Items[0].Kind == format.Term || p.Items[0].Kind == format.Field) {return strings.SplitN(p.Items[0].Text, ".", 2)[0]}; return "значение" }
