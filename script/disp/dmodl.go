// epi/script/disp/dmodl.go
// dmodl: запись фрейма (.uic) моделями — пары строк «l-<g> левый» / «r-<g> правый», g — гаусс-индекс (Gindx); «Имя : значение» — та же модель, индекс даётся при записи;
// тело — модели по списку Corpus: слева имя — определение, тело идёт дальше; слева предикация — переход, тело кончается; имена своего фрейма — короткие
package disp
import ("fmt"; "path/filepath"; "strings"; "unicode"; "unicode/utf8"; "epi/script/arca"; "epi/script/format")
// ReadModels: модели текста концепта по порядку — текст разбирается один раз; строка, не модель и не «Имя : значение», — тело прежней записи (legacy)
func ReadModels(b []byte) ([]Model, []string, error) {
vs, err := format.Parse(string(b))
if err != nil {return nil, nil, err}
var ms []Model
var legacy []string
at := map[string]int{}
for _, seg := range segments(vs) {
	if len(seg) > 0 && seg[0].Kind == format.Term {
		if m := slotKey.FindStringSubmatch(seg[0].Text); m != nil {
			i, ok := at[m[2]]
			if !ok {i = len(ms); at[m[2]] = i; ms = append(ms, Model{G: m[2]})}
			rest := append([]format.Value{}, seg[1:]...)
			if m[1] == "l" {ms[i].L, ms[i].lv = format.Canon(rest), rest} else {ms[i].R, ms[i].rv = format.Canon(rest), rest}
			continue}
		if len(seg) >= 2 && seg[1].Kind == format.Op && seg[1].Text == ":" && IsParam(seg[0].Text+" :") {
			rest := append([]format.Value{}, seg[2:]...)
			ms = append(ms, Model{L: seg[0].Text, lv: seg[:1:1], R: format.Canon(rest), rv: rest}); continue}}
	legacy = append(legacy, format.Canon(seg))}
for _, m := range ms {if m.L == "" {return nil, nil, fmt.Errorf("модель %s без левого слота", m.G)}}; return ms, legacy, nil }
// slots: слоты модели разобранными (разбор — один раз; модель из записи — уже разобрана)
func (m *Model) slots() ([]format.Value, []format.Value, error) {
if m.lv == nil && m.L != "" {v, err := format.Parse(m.L); if err != nil {return nil, nil, err}; m.lv = v}
if m.rv == nil && m.R != "" {v, err := format.Parse(m.R); if err != nil {return nil, nil, err}; m.rv = v}; return m.lv, m.rv, nil }
// ModelsText: модели строками «l-<g> …» / «r-<g> …», затем тело прежней записи
func ModelsText(ms []Model, legacy []string) []string {
var out []string
for _, m := range ms {out = append(out, strings.TrimRight("l-"+m.G+" "+m.L, " "), strings.TrimRight("r-"+m.G+" "+m.R, " "))}; return append(out, legacy...) }
// EpiLines: поток предикаций .epi — предикация на строку, значениями; строка, которую грамматика не читает, — одной строкой (String) с её текстом
func EpiLines(b []byte) [][]format.Value {
var out [][]format.Value
for _, l := range strings.Split(string(b), "\n") {
	if l = strings.TrimSpace(l); l == "" {continue}
	vs, err := format.Parse(l)
	if err != nil || len(vs) == 0 {vs = []format.Value{{Kind: format.String, Text: l}}}
	out = append(out, vs)}; return out }
// CorpusOf: индексы тела (правый слот модели Corpus) и сама модель Corpus; тела нет — nil
func CorpusOf(ms []Model) (map[string]int, *Model) {
for i := range ms {
	if format.SameTerm(ms[i].L, CorpusKey) {
		at := map[string]int{}
		for j, g := range strings.Fields(strings.Trim(ms[i].R, "[ ]")) {at[g] = j}; return at, &ms[i]}}; return nil, nil }
// outerModels: модели вне тела (не Corpus и не модели по его списку)
func outerModels(ms []Model) []*Model {
body, cm := CorpusOf(ms)
var out []*Model
for i := range ms {
	m := &ms[i]
	if _, ok := body[m.G]; (ok && m.G != "") || m == cm {continue}
	if l, _, err := m.slots(); err != nil || !isName(l) {continue}
	out = append(out, m)}; return out }
// ModelSlot: ключ «l-OOT» / «r-OOT» — слот модели по индексу: сторона (l, r) и индекс
func ModelSlot(k string) (string, string, bool) {
m := slotKey.FindStringSubmatch(k)
if m == nil {return "", "", false}; return m[1], m[2], true }
// SitusRows: ситуации процесса — модели «l- номер» / «r- объект препозиция объект» (вне Corpus): строки номер, объект, препозиция, объект
func SitusRows(ms []Model) [][4]string {
var out [][4]string
for _, m := range ms {
	l, r, err := m.slots()
	if err != nil || len(l) != 1 || l[0].Kind != format.Integer || len(r) != 3 {continue}
	out = append(out, [4]string{l[0].Text, r[0].Text, r[1].Text, r[2].Text})}; return out }
// SlotRows: модели тела для линзы — по Corpus, затем модели с индексом не по Corpus и не параметры (слева не имя), последней — сама Corpus
func SlotRows(ms []Model) []Model {
body, cm := CorpusOf(ms)
out := make([]Model, len(body))
var rest []Model
for _, m := range ms {
	if j, ok := body[m.G]; ok && m.G != "" {out[j] = m; continue}
	if l, _, err := m.slots(); m.G != "" && (err != nil || !isName(l)) {rest = append(rest, m)}}
out = append(out, rest...)
if cm != nil {out = append(out, *cm)}; return out }
// ParamLines: модели вне тела строками «Имя : значение»; в слоте несколько имён без препозиции — список [ … ]
func ParamLines(ms []Model) []string {
var out []string
for _, m := range outerModels(ms) {_, r, _ := m.slots(); out = append(out, strings.TrimRight(m.L+" : "+listSlot(m.R, r), " "))}; return out }
// FrameVals: фрейм для интерпретатора значениями, без текста: параметры — ключ и значение (несколько имён — список; у фрейма с телом в живой формуле — formula — короткие имена своего фрейма полные),
// тело — предикации по Corpus (bodyVals); строки файла не склеиваются: у верхних значений строки нет
func FrameVals(frame string, ms []Model) ([]string, [][]format.Value, [][]format.Value, error) {
_, cm := CorpusOf(ms)
var own map[string]bool
if cm != nil {own = ownNames(ms)}
var keys []string
var vals [][]format.Value
for _, m := range outerModels(ms) {
	_, r, err := m.slots()
	if err != nil {return nil, nil, nil, err}
	switch {
	case cm != nil && formula(r) && !format.SameTerm(m.L, "In") && !format.SameTerm(m.L, "Ex"): r = qualify(r, own, frame, false)
	case parsel(r): r = []format.Value{{Kind: format.Array, Items: r}}}
	keys, vals = append(keys, m.L), append(vals, flat(r))}
if cm == nil {return keys, vals, nil, nil}
body, err := bodyVals(frame, ms, own)
return keys, vals, body, err }
// flat: значения без строк файла (segments не делит по ним, Canon не переносит)
func flat(vs []format.Value) []format.Value {
if vs == nil {return nil}
out := make([]format.Value, len(vs))
for i, v := range vs {v.Line, v.End, v.Items = 0, 0, flat(v.Items); out[i] = v}; return out }
// parsel: два и больше имени без препозиции — список
func parsel(vs []format.Value) bool {
if len(vs) < 2 {return false}
for _, v := range vs {if v.Kind != format.Term {return false}}; return true }
// formula: значение — предикация (живая формула): больше одного значения и не только блоки (списки, связи [ прямые ] [ обратные ])
func formula(vs []format.Value) bool {
if len(vs) < 2 {return false}
for _, v := range vs {if v.Kind != format.Array {return true}}; return false }
// listSlot: слот (текст r, разобранный vs) из нескольких имён без препозиции — список [ … ]
func listSlot(r string, vs []format.Value) string {
if parsel(vs) {return "[ " + r + " ]"}; return r }
// BareSlot: список из двух и больше имён — в слот без скобок (обратное listSlot)
func BareSlot(r string) string {
vs, err := format.Parse(r)
if err != nil || len(vs) != 1 || vs[0].Kind != format.Array || len(vs[0].Items) < 2 {return r}
for _, v := range vs[0].Items {if v.Kind != format.Term {return r}}; return format.Canon(vs[0].Items) }
// isName: слот — одно имя (терм или поле)
func isName(vs []format.Value) bool { return len(vs) == 1 && (vs[0].Kind == format.Term || vs[0].Kind == format.Field) }
// inner: слот в внешних скобках — без них (в слоте скобки не нужны)
func inner(vs []format.Value) []format.Value {
if len(vs) == 1 && vs[0].Kind == format.Expr {return vs[0].Items}; return vs }
// ownNames: имена своего фрейма — левые слоты-имена моделей, роли In и Conseq, имя из Ex, имена слева от «:» и значения As внутри слотов тела
func ownNames(ms []Model) map[string]bool {
own := map[string]bool{}
var scan func(vs []format.Value, obj bool)
scan = func(vs []format.Value, obj bool) {
	for i, v := range vs {
		next := i+1 < len(vs) && vs[i+1].Kind == format.Op && vs[i+1].Text == ":"
		if v.Kind == format.Term && next && !obj {own[format.Key(v.Text)] = true}
		if obj && v.Kind == format.Term && format.SameTerm(v.Text, "As") && i+2 < len(vs) && vs[i+2].Kind == format.Term {own[format.Key(vs[i+2].Text)] = true}
		if v.Kind == format.Array || v.Kind == format.Expr || v.Kind == format.Object {scan(v.Items, v.Kind == format.Object)}}}
for i := range ms {
	m := &ms[i]
	l, r, _ := m.slots()
	if isName(l) && l[0].Kind == format.Term {own[format.Key(l[0].Text)] = true}
	if format.SameTerm(m.L, "In") || format.SameTerm(m.L, "Conseq") || format.SameTerm(m.L, "Ex") {for _, n := range termNames(r) {own[format.Key(n)] = true}}
	if !format.SameTerm(m.L, CorpusKey) {scan(l, false); scan(r, false)}}; return own }
// qualify: короткое имя своего фрейма — полное «Фрейм.Имя»; имя перед [ ] или { } — вызов фрейма, ключ объекта — не имя
func qualify(vs []format.Value, own map[string]bool, frame string, obj bool) []format.Value {
out := make([]format.Value, len(vs))
for i, v := range vs {
	call := i+1 < len(vs) && (vs[i+1].Kind == format.Array || vs[i+1].Kind == format.Object)
	key := obj && i+1 < len(vs) && vs[i+1].Kind == format.Op && vs[i+1].Text == ":"
	switch {
	case v.Kind == format.Term && own[format.Key(v.Text)] && !call && !key: v.Kind, v.Text = format.Field, frame+"."+v.Text
	case v.Kind == format.Array || v.Kind == format.Expr || v.Kind == format.Object: v.Items = qualify(v.Items, own, frame, v.Kind == format.Object)}
	out[i] = v}; return out }
// unqualify: «Фрейм.Имя» своего фрейма — короткое имя
func unqualify(vs []format.Value, frame string) []format.Value {
out := make([]format.Value, len(vs))
for i, v := range vs {
	if v.Kind == format.Field {if f, n, ok := strings.Cut(v.Text, "."); ok && format.SameTerm(f, frame) && !strings.Contains(n, ".") {v.Kind, v.Text = format.Term, n}}
	if v.Kind == format.Array || v.Kind == format.Expr || v.Kind == format.Object {v.Items = unqualify(v.Items, frame)}
	out[i] = v}; return out }
// BodyPreds: тело фрейма предикациями-текстом (bodyVals) — для линзы
func BodyPreds(frame string, ms []Model) ([]string, error) {
vs, err := bodyVals(frame, ms, ownNames(ms))
var out []string
for _, v := range vs {out = append(out, format.Canon(v))}; return out, err }
// bodyVals: тело фрейма — предикации для интерпретатора по списку Corpus: слева имя — «Фрейм.Имя : ( правый )», слева предикация — «( левый ) -> правый»;
// слева имя самого фрейма, а Ex — не оно, — значение фрейма (правый слот как есть)
func bodyVals(frame string, ms []Model, own map[string]bool) ([][]format.Value, error) {
body, cm := CorpusOf(ms)
if cm == nil {return nil, nil}
ex := ""
for _, m := range ms {if format.SameTerm(m.L, "Ex") {ex = m.R}}
bm := make([]*Model, len(body))
for i := range ms {if j, ok := body[ms[i].G]; ok {bm[j] = &ms[i]}}
var out [][]format.Value
for j, m := range bm {
	if m == nil {return nil, fmt.Errorf("%s.Corpus: нет модели %s", frame, strings.Fields(strings.Trim(cm.R, "[ ]"))[j])}
	l, r, err := m.slots()
	if err != nil {return nil, err}
	rq := qualify(r, own, frame, false)
	switch {
	case isName(l) && format.SameTerm(l[0].Text, frame) && !format.SameTerm(ex, frame): out = append(out, flat(rq))
	case isName(l):
		if len(rq) > 1 {rq = []format.Value{{Kind: format.Expr, Items: rq}}}
		out = append(out, flat(append(append(qualify(l, own, frame, false), format.Value{Kind: format.Op, Text: ":"}), rq...)))
	default: out = append(out, flat(append([]format.Value{{Kind: format.Expr, Items: qualify(l, own, frame, false)}, {Kind: format.Op, Text: "->"}}, rq...)))}}; return out, nil }
// ToModels: предикации тела прежней записи — модели тела (без индексов): «A -> B» — слева A (имя-флаг — «A = @true»), справа B (блок из одной предикации — она сама); «Имя : X» — слева имя, справа X;
// предикация без перехода и определения: последняя у фрейма без Ex — слева имя фрейма (значение фрейма), иначе — слева Z (действие, результат не нужен; как As : Z у recur);
// «Имя : предикация» без внешних скобок (живая формула) — не тело, а параметр фрейма (live); имена своего фрейма — короткие, внешние скобки слота — без них; ex — значение Ex фрейма
func ToModels(frame, ex string, preds []string) ([]Model, []Model, error) {
var out, live []Model
for n, p := range preds {
	vs, err := format.Parse(p)
	if err != nil {return nil, nil, err}
	k := -1
	for i, v := range vs {if v.Kind == format.Op && v.Text == "->" {k = i; break}}
	var l, r []format.Value
	switch {
	case k > 0:
		l, r = append([]format.Value{}, inner(vs[:k])...), inner(vs[k+1:])
		if isName(l) {l = append(l, format.Value{Kind: format.Op, Text: "="}, format.Value{Kind: format.Literal, Text: "@true"})}
		if len(r) == 1 && r[0].Kind == format.Array {if ps, err := Split(format.Canon(r[0].Items)); err == nil && len(ps) == 1 {r = r[0].Items}}
	case len(vs) > 3 && vs[1].Kind == format.Op && vs[1].Text == ":" && isName(vs[:1]):
		live = append(live, Model{L: format.Canon(unqualify(vs[:1], frame)), R: format.Canon(unqualify(vs[2:], frame))}); continue
	case len(vs) >= 2 && vs[1].Kind == format.Op && vs[1].Text == ":" && isName(vs[:1]): l, r = vs[:1], inner(vs[2:])
	case n == len(preds)-1 && ex == "": l, r = []format.Value{{Kind: format.Term, Text: frame}}, inner(vs)
	default: l, r = []format.Value{{Kind: format.Term, Text: "Z"}}, inner(vs)}
	out = append(out, Model{L: format.Canon(unqualify(l, frame)), R: format.Canon(unqualify(r, frame))})}; return out, live, nil }
// LineKey: параметр строки «Параметр : …»
func LineKey(line string) string {
k, _, _ := strings.Cut(line, " "); return k }
// IsParam: строка концепта — параметр «Имя : значение» или «Имя :» (имя с прописной, без точки), иначе тело фрейма
func IsParam(l string) bool {
f := strings.Fields(l)
if len(f) < 2 || f[1] != ":" || strings.Contains(f[0], ".") {return false}
r, _ := utf8.DecodeRuneInString(f[0]); return unicode.IsUpper(r) }
// termNames: имена (термы) значений, вглубь блоков
func termNames(vs []format.Value) []string {
var ns []string
for _, v := range vs {if v.Kind == format.Array {ns = append(ns, termNames(v.Items)...)} else if v.Kind == format.Term {ns = append(ns, v.Text)}}; return ns }
// LoadFrame: фрейм из моделей в контекст env значениями (FrameVals, RunVals): параметры «Фрейм.Ключ : значение», тело «Фрейм : [ … ]»;
// у параметра-связи (link) — только прямой список
func (in *Interp) LoadFrame(env *Env, frame string, ms []Model, link func(string) bool) error {
keys, vals, body, err := FrameVals(frame, ms)
if err != nil {return err}
colon := format.Value{Kind: format.Op, Text: ":"}
for i, k := range keys {
	v := vals[i]
	if link != nil && link(k) && len(v) > 1 {v = v[:1]}
	if _, err := in.RunVals(append([]format.Value{{Kind: format.Field, Text: frame + "." + k}, colon}, v...), env); err != nil {return err}}
if len(body) == 0 {return nil}
var items []format.Value
for i, p := range body {
	if i > 0 {items = append(items, format.Value{Kind: format.Op, Text: "."})}
	items = append(items, p...)}
_, err = in.RunVals([]format.Value{{Kind: format.Term, Text: frame}, colon, {Kind: format.Array, Items: items}}, env); return err }
// ConceptLines: параметры концепта строками «Параметр : значение» (модели вне тела) и строки тела прежней записи
func ConceptLines(b []byte) ([]string, error) {
ms, legacy, err := ReadModels(b)
if err != nil {return nil, err}; return append(ParamLines(ms), legacy...), nil }
// ReadLink: прямой список связи (и синонимов Alias) param в файле концепта path
func ReadLink(path, param string) []string {
b, err := arca.Read(path)
if err != nil {return nil}
lines, err := ConceptLines(b)
if err != nil {return nil}
for _, l := range lines {
	if !IsParam(l) || !format.SameTerm(LineKey(l), param) {continue}
	vs, err := format.Parse(strings.TrimSpace(l[strings.Index(l, ":")+1:]))
	if err != nil || len(vs) == 0 {return nil}; return format.Names(vs[:1])}; return nil }
// ConceptName: имя концепта из имени файла с прописной первой буквой (К/В/А/Д/Р/А/Т/квадрат.uic → Квадрат)
func ConceptName(path, root string) string { return format.Capital(strings.TrimSuffix(filepath.Base(path), ".uic")) }
