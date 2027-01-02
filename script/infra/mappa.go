// epi/script/infra/mappa.go
package main
import ("fmt"; "math"; "net/url"; "sort"; "strconv"; "strings"; "epi/script/arca"; "epi/script/disp"; "epi/script/format")
// карта события (mappa): Koord концепта — пары «широта долгота»; одна пара — точка, цепочка — линия, замкнутая цепочка (последняя пара — первая) — суша, контур в контуре — вода (озеро), в воде — снова суша (остров);
// состояние мира к событию: от начала цепочки I-process к событию — ситуации каждого, затем переходы его Corpus «( было ) -> ( стало )» (@none — пусто): было снимается, стало ставится; «A п B», у одного точка, у другого нет Koord — значок другого у точки; точка в ситуациях — тёмная, прочие — бледные; подписи — без наложений: точка — справа, слева, выше или ниже, иначе только подсказка; линия — у первой свободной видимой точки от истока; границы — по всем точкам темы с полем
// mappaz: mappa Событие или mappa [ Событие Центр ] — карта в svg-спутник события; с центром — только центр и соседи по его графу (прямые и обратные связи, синонимы), рамка — по их Koord (концепта с Process, иначе — ошибка, чтобы не затереть картинку); ответ — имя события
func (q *Medium) mappaz(arg format.Value) (format.Value, bool) {
ev, ce := arg, format.Value{}
if arg.Kind == format.Array && len(arg.Items) == 2 {ev, ce = arg.Items[0], arg.Items[1]}
if q.theme == "" || ev.Kind != format.Term || ce.Text != "" && ce.Kind != format.Term {q.in.RawErr = fmt.Errorf("mappa Событие или mappa [ Событие Центр ]"); return format.Value{}, false}
p := q.cidx[strings.ToLower(ev.Text)]
if p == "" {q.in.RawErr = fmt.Errorf("концепта %s в теме нет", ev.Text); return format.Value{}, false}
if setting(p, "Process") == "" {q.in.RawErr = fmt.Errorf("mappa — для концепта с Process: у %s его нет", ev.Text); return format.Value{}, false}
co, nm := map[string][]float64{}, map[string]string{}
for k, cp := range q.cidx {
	b, err := arca.Read(cp)
	if err != nil {continue}
	lines, _ := disp.ConceptLines(b)
	for _, l := range lines {
		if !disp.IsParam(l) || !format.SameTerm(disp.LineKey(l), "Koord") {continue}
		vs, err := format.Parse(strings.TrimSpace(l[strings.Index(l, ":")+1:]))
		if err != nil {continue}
		if len(vs) == 1 && vs[0].Kind == format.Array {vs = vs[0].Items}
		var xs []float64
		for _, v := range vs {if v.Kind == format.Integer || v.Kind == format.Decimal {if f, err := strconv.ParseFloat(v.Text, 64); err == nil {xs = append(xs, f)}}}
		if len(xs) >= 2 && len(xs)%2 == 0 {co[k], nm[k] = xs, disp.ConceptName(cp, "")}}}
paths := []string{p}
for i := 0; i < len(paths); i++ {for _, n := range settingList(paths[i], "I-process") {if x := q.cidx[strings.ToLower(n)]; x != "" && !format.Has(paths, x) {paths = append(paths, x)}}}
var st [][3]string
for i := len(paths) - 1; i >= 0; i-- {
	ms, _, err := readModelsAt(paths[i])
	if err != nil {continue}
	for _, r := range disp.SitusRows(ms) {st = append(st, [3]string{r[1], r[2], r[3]})}
	at, _ := disp.CorpusOf(ms)
	var tr []disp.Model
	for _, m := range ms {if _, ok := at[m.G]; ok {tr = append(tr, m)}}
	sort.SliceStable(tr, func(a, b int) bool {return at[tr[a].G] < at[tr[b].G]})
	for _, m := range tr {
		var lr [2][]string
		ok := true
		for j, s := range []string{m.L, m.R} {
			vs, err := format.Parse(s)
			if err != nil {ok = false; break}
			if len(vs) == 1 && len(vs[0].Items) == 3 {vs = vs[0].Items}
			if len(vs) == 1 && vs[0].Kind == format.Literal && vs[0].Text == "@none" {continue}
			if len(vs) != 3 {ok = false; break}
			lr[j] = []string{vs[0].Text, vs[1].Text, vs[2].Text}}
		l, r := lr[0], lr[1]
		if !ok || l == nil && r == nil {continue}
		if l != nil {for j, s := range st {if strings.EqualFold(s[0], l[0]) && strings.EqualFold(s[1], l[1]) && strings.EqualFold(s[2], l[2]) {st = append(st[:j], st[j+1:]...); break}}}
		if r != nil {st = append(st, [3]string{r[0], r[1], r[2]})}}}
act, mark := map[string]bool{}, map[string][]string{}
for _, r := range st {
	a, b := strings.ToLower(r[0]), strings.ToLower(r[2])
	for _, s := range [][2]string{{a, b}, {b, a}} {
		if len(co[s[0]]) != 2 {continue}
		act[s[0]] = true
		if _, ok := co[s[1]]; !ok {if x := q.cidx[s[1]]; x != "" {n := disp.ConceptName(x, ""); if !format.Has(mark[s[0]], n) {mark[s[0]] = append(mark[s[0]], n)}}}}}
var only map[string]bool
if ce.Text != "" {
	cp := q.cidx[strings.ToLower(ce.Text)]
	if cp == "" {q.in.RawErr = fmt.Errorf("концепта %s в теме нет", ce.Text); return format.Value{}, false}
	al, ln, _ := q.nexusData(disp.ConceptName(cp, ""))
	only = map[string]bool{strings.ToLower(ce.Text): true}
	for _, n := range al {only[strings.ToLower(n)] = true}
	for _, v := range ln {for _, n := range append(v[0], v[1]...) {only[strings.ToLower(n)] = true}}}
la0, la1, lo0, lo1 := 90.0, -90.0, 180.0, -180.0
for k, xs := range co {
	if only == nil && len(xs) != 2 || only != nil && !only[k] {continue}
	for i := 0; i+1 < len(xs); i += 2 {la0, la1, lo0, lo1 = math.Min(la0, xs[i]), math.Max(la1, xs[i]), math.Min(lo0, xs[i+1]), math.Max(lo1, xs[i+1])}}
if la0 > la1 {q.in.RawErr = fmt.Errorf("нет точек Koord для карты"); return format.Value{}, false}
la0, la1, lo0, lo1 = la0-1, la1+1, lo0-1.5, lo1+1.5
c := math.Cos((la0 + la1) / 2 * math.Pi / 180)
W, m, top := 720.0, 20.0, 80.0
k := (W - 2*m) / ((lo1 - lo0) * c)
H := top + (la1-la0)*k + m
X := func(lo float64) float64 {return m + (lo-lo0)*c*k}
Y := func(la float64) float64 {return top + (la1-la)*k}
d := func(xs []float64) string {
	var s []string
	for i := 0; i+1 < len(xs); i += 2 {s = append(s, fmt.Sprintf("%.1f %.1f", X(xs[i+1]), Y(xs[i])))}
	return "M" + strings.Join(s, " L") }
esc := strings.NewReplacer("&", "&amp;", "<", "&lt;", ">", "&gt;", `"`, "&quot;")
keys := make([]string, 0, len(co))
for k := range co {keys = append(keys, k)}
sort.Strings(keys)
var sb strings.Builder
fmt.Fprintf(&sb, "<svg xmlns=\"http://www.w3.org/2000/svg\" viewBox=\"0 0 %.0f %.0f\" width=\"%.0f\" height=\"%.0f\">\n", W, H, W, H)
sb.WriteString("<style>.sea{fill:#d7e6ef}.land{fill:#f4ecd8;stroke:#c9b48e}.line{fill:none;stroke:#3f7fae;stroke-width:2.2;stroke-linejoin:round;stroke-linecap:round}.pt{fill:#fff;stroke:#5a4632;stroke-width:2}.pl{fill:#fff;stroke:#b8a888;stroke-width:1.5}.tl{font:600 16px Georgia,serif;fill:#2e2418}.tp{font:15px Georgia,serif;fill:#9a8a70}.rl{font:italic 14px Georgia,serif;fill:#2c5f86}.ttl{font:700 40px Georgia,serif;fill:#5a3a1a}</style>\n")
fmt.Fprintf(&sb, "<rect class=\"sea\" width=\"%.0f\" height=\"%.0f\"/>\n", W, H)
var land []string
for _, k := range keys {if xs := co[k]; len(xs) >= 8 && xs[0] == xs[len(xs)-2] && xs[1] == xs[len(xs)-1] {land = append(land, d(xs)+" Z")}}
if len(land) > 0 {fmt.Fprintf(&sb, "<path class=\"land\" fill-rule=\"evenodd\" d=\"%s\"/>\n", strings.Join(land, " "))}
for _, k := range keys {if xs := co[k]; len(xs) >= 4 && !(len(xs) >= 8 && xs[0] == xs[len(xs)-2] && xs[1] == xs[len(xs)-1]) {fmt.Fprintf(&sb, "<path class=\"line\" d=\"%s\"/>\n", d(xs))}}
var busy [][4]float64
free := func(b [4]float64) bool {
	if b[0] < 0 || b[1] < 0 || b[2] > W || b[3] > H {return false}
	for _, o := range busy {if b[0] < o[2] && o[0] < b[2] && b[1] < o[3] && o[1] < b[3] {return false}}
	return true }
busy = append(busy, [4]float64{m, 16, m + float64(len([]rune(disp.ConceptName(p, "")))+7)*22, 64})
var pts []string
for _, k := range keys {if xs := co[k]; len(xs) == 2 && (only == nil || only[k]) && xs[0] >= la0 && xs[0] <= la1 && xs[1] >= lo0 && xs[1] <= lo1 {pts = append(pts, k)}}
sort.SliceStable(pts, func(a, b int) bool {if act[pts[a]] != act[pts[b]] {return act[pts[a]]}; return len(mark[pts[a]]) > len(mark[pts[b]])})
for _, k := range pts {
	x, y := X(co[k][1]), Y(co[k][0])
	busy = append(busy, [4]float64{x - 6, y - 6, x + 6, y + 6})
	cl := "pl"
	if act[k] {cl = "pt"}
	t := nm[k]
	if len(mark[k]) > 0 {t += ": " + strings.Join(mark[k], ", ")}
	fmt.Fprintf(&sb, "<circle class=\"%s\" cx=\"%.1f\" cy=\"%.1f\" r=\"5\"><title>%s</title></circle>\n", cl, x, y, esc.Replace(t))}
for _, k := range pts {
	x, y := X(co[k][1]), Y(co[k][0])
	tl, cw := "tp", 8.2
	if act[k] {tl, cw = "tl", 9.2}
	w, iw := float64(len([]rune(nm[k])))*cw, float64(len(mark[k]))*22
	for _, c := range [][2]float64{{1, 0}, {-1, 0}, {1, 16}, {-1, 16}, {1, -16}, {-1, -16}} {
		lx, ix := x+9, x+9
		if c[0] < 0 {lx, ix = x-9-w, x-9-iw}
		ly := y + 5 + c[1]
		lb := [4]float64{lx, ly - 13, lx + w, ly + 3}
		ib := [4]float64{ix, ly - 35, ix + iw, ly - 15}
		if !free(lb) || iw > 0 && !free(ib) {continue}
		busy = append(busy, lb)
		if iw > 0 {busy = append(busy, ib)}
		fmt.Fprintf(&sb, "<text class=\"%s\" x=\"%.1f\" y=\"%.1f\">%s</text>\n", tl, lx, ly, esc.Replace(nm[k]))
		for i, n := range mark[k] {
			jx := ix + float64(i)*22
			if q.iconFile(n, false) != "" {fmt.Fprintf(&sb, "<image href=\"/api/icon?name=%s\" x=\"%.1f\" y=\"%.1f\" width=\"20\" height=\"20\"><title>%s</title></image>\n", url.QueryEscape(n), jx, ly-35, esc.Replace(n)); continue}
			fmt.Fprintf(&sb, "<g><title>%s</title><rect x=\"%.1f\" y=\"%.1f\" width=\"20\" height=\"20\" rx=\"4\" fill=\"#8a5a2b\"/><text x=\"%.1f\" y=\"%.1f\" text-anchor=\"middle\" style=\"font:700 13px Georgia,serif;fill:#fff\">%s</text></g>\n", esc.Replace(n), jx, ly-35, jx+10, ly-20, esc.Replace(string([]rune(n)[:1])))}
		break}}
for _, k := range keys {
	xs := co[k]
	if len(xs) < 4 || len(xs) >= 8 && xs[0] == xs[len(xs)-2] && xs[1] == xs[len(xs)-1] {continue}
	w := float64(len([]rune(nm[k]))) * 7.6
	for i := 0; i+1 < len(xs); i += 2 {
		if xs[i] < la0 || xs[i] > la1 || xs[i+1] < lo0 || xs[i+1] > lo1 {continue}
		lx, ly := X(xs[i+1])+6, Y(xs[i])-6
		b := [4]float64{lx, ly - 12, lx + w, ly + 3}
		if !free(b) {continue}
		busy = append(busy, b)
		fmt.Fprintf(&sb, "<text class=\"rl\" x=\"%.1f\" y=\"%.1f\">%s</text>\n", lx, ly, esc.Replace(nm[k]))
		break}}
t := disp.ConceptName(p, "")
if a := setting(p, "Annus"); a != "" {t = a + " · " + t}
fmt.Fprintf(&sb, "<text class=\"ttl\" x=\"%.0f\" y=\"56\">%s</text>\n</svg>\n", m, esc.Replace(t))
if _, err := q.writeSat(disp.ConceptName(p, ""), "svg", sb.String()); err != nil {q.in.RawErr = err; return format.Value{}, false}
return format.Value{Kind: format.Term, Text: disp.ConceptName(p, "")}, true }
