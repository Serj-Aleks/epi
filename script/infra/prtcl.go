// epi/script/infra/prtcl.go
package main
import ("fmt"; "log"; "os"; "path/filepath"; "sort"; "strconv"; "strings"; "epi/script/arca"; "epi/script/disp"; "epi/script/format")
// протокол темы: сеансы, ignor, запись шагов диалога, интерпретация с вопросами в браузер, состояние
// ignor, seans: файлы протокола темы
func (q *Medium) ignor() string            { return filepath.Join(q.themaDir(), "prtcl", "ignor.epi") }
func (q *Medium) seans(name string) string { return filepath.Join(q.themaDir(), "prtcl", name) }
// list: сеансы протокола, новые первыми; закрытый — файл только для чтения — системный фрейм Seans (пары «имя, закрыт»)
func (q *Medium) list() ([]SeansRow, error) {
if q.theme == "" {return nil, nil}
v, err := q.core.Invoke("Seans", []format.Value{{Kind: format.String, Text: q.theme}}, q.cenv)
if err != nil {return nil, err}
var ss []SeansRow
for _, p := range v.Items {if len(p.Items) == 2 {ss = append(ss, SeansRow{Name: p.Items[0].Text, Closed: p.Items[1].Text == "@true"})}}; return ss, nil }
// switchTo: сделать сеанс текущим; строки сеанса — модели «[ предикация ] -> интерпретация» (ошибка — «-> mistk "текст"»), диалог показывается
// каким был, заново не выполняется; строка, которую грамматика не читает, — как текст с ошибкой
func (q *Medium) switchTo(name string) error {
st, err := arca.Info(q.seans(name))
if err != nil {return err}
b, err := arca.Read(q.seans(name))
if err != nil {return err}
var turns []Turn
for i, vs := range disp.EpiLines(b) {
	if len(vs) == 1 && vs[0].Kind == format.String {
		p, a, _ := strings.Cut(vs[0].Text, " -> ")
		turns = append(turns, Turn{Pred: strings.TrimSpace(strings.TrimSuffix(strings.TrimPrefix(strings.TrimSpace(p), "["), "]")), Answer: "строка не читается грамматикой: " + a, Error: true}); continue}
	if len(vs) < 3 || vs[1].Kind != format.Op || vs[1].Text != "->" {return fmt.Errorf("%s: модель %d: ожидалась «[ … ] -> …»", name, i+1)}
	t := Turn{Pred: vs[0].Text}
	if vs[0].Kind == format.Array {t.Pred = format.Canon(vs[0].Items)}
	t.Answer, t.Error = shown(vs[2:])
	turns = append(turns, t)}
q.cur, q.closed, q.turns = name, st.Mode().Perm()&0200 == 0, turns; q.saveState(); return nil }
// newSeans: открыть сеанс — имя даёт системный фрейм Novus (seans-<сегодня>.epi); в тот же день сеанс продолжается; открытый в теме сеанс один — прочие открытые закрываются (closeOthers)
func (q *Medium) newSeans() error {
v, err := q.core.Invoke("Novus", []format.Value{{Kind: format.Integer, Text: "0"}}, q.cenv)
if err != nil || v.Kind != format.String {return fmt.Errorf("системный фрейм Novus (имя сеанса) не ответил: %v", err)}
name := v.Text
if err := q.closeOthers(name); err != nil {return err}
if st, err := arca.Info(q.seans(name)); err == nil {if st.Mode().Perm()&0200 == 0 {return fmt.Errorf("сеанс %s сегодня уже закрыт; его можно открыть для чтения", name)}} else if err := arca.Write(q.seans(name), nil); err != nil {return err}; return q.switchTo(name) }
// closeOthers: закрыть для записи все открытые сеансы темы, кроме name — история темы одна, без ветвлений; перед закрытием — версии изменившихся концептов (versAll, сеанс — последний из закрываемых)
func (q *Medium) closeOthers(name string) error {
es, err := arca.Catalog(filepath.Join(q.themaDir(), "prtcl"))
if err != nil {return nil}
var open []string
for _, e := range es {
	n := e.Name()
	if n == name || !strings.HasPrefix(n, "seans-") || !strings.HasSuffix(n, ".epi") {continue}
	if st, err := arca.Info(q.seans(n)); err == nil && st.Mode().Perm()&0200 != 0 {open = append(open, n)}}
if len(open) == 0 {return nil}
sort.Strings(open)
q.versAll(open[len(open)-1])
for _, n := range open {if err := arca.Lock(q.seans(n)); err != nil {return err}}
return nil }
// record: шаг диалога строкой сеанса «[ предикация ] -> интерпретация» — системный фрейм Versus (нечитаемое и ошибка — строками, ошибка — «-> mistk "текст"»); не ответил — строка как есть (в журнал)
func (q *Medium) record(t Turn) string {
e := "@false"
if t.Error {e = "@true"}
v, err := q.core.Invoke("Versus", []format.Value{{Kind: format.String, Text: t.Pred}, {Kind: format.String, Text: t.Answer}, {Kind: format.Literal, Text: e}}, q.cenv)
if err != nil || v.Kind != format.String {log.Printf("Versus: %v", err); return t.Pred + " -> " + t.Answer + "\n"}; return v.Text }
// epiParam: значение параметра key в потоке предикаций path («Ключ : значение»); нет — false
func epiParam(path, key string) ([]format.Value, bool) {
b, err := arca.Read(path)
if err != nil {return nil, false}
for _, vs := range disp.EpiLines(b) {if isEpiParam(vs) && format.SameTerm(vs[0].Text, key) {return vs[2:], true}}; return nil, false }
// writeEpiParam: «Ключ : значение» в потоке предикаций path — заменяет строку параметра key или дописывается
func writeEpiParam(path, key string, v []format.Value) error {
line, found := key+" : "+format.Canon(v), false
var ls []string
if b, err := arca.Read(path); err == nil {
	for _, l := range strings.Split(string(b), "\n") {
		if strings.TrimSpace(l) == "" {continue}
		if vs, err := format.Parse(l); err == nil && isEpiParam(vs) && format.SameTerm(vs[0].Text, key) {if found {continue}; l, found = line, true}
		ls = append(ls, l)}}
if !found {ls = append(ls, line)}; return arca.WriteLines(path, ls) }
// isEpiParam: предикация — «Ключ : значение»
func isEpiParam(vs []format.Value) bool { return len(vs) > 2 && vs[1].Kind == format.Op && vs[1].Text == ":" }
// start: интерпретация в отдельной горутине — вопросы диспетчера уходят в браузер, ответы возвращаются
// на каждую предикацию строки свой ответ, в сеанс — сразу (перезапуск сервера не теряет сделанного); непрочитанное — как нераспознанное (вопрос, не ошибка)
func (q *Medium) start(text string) *job {
r := q.newJob(len(q.in.Unknown))
go func() {
	preds, err := disp.Split(text)
	if err != nil {
		q.in.Unreadable(text, err)
		r.addTurn(q, Turn{Pred: text, Answer: "@none"})}
	q.runPreds(r, preds, nil)}(); return r }
// newJob: задание — вопросы диспетчера (Ask, choose) уходят в браузер; перед вопросом на границе записи — снимок машины в pendens.uic (savePendens),
// вопрос из Go-кода (выбор, нечитаемое) — снимка нет; known — сколько нераспознанного было до задания
func (q *Medium) newJob(known int) *job {
r := &job{questions: make(chan ask), answers: make(chan string), done: make(chan []Turn, 1), known: known}
q.in.Ask = func(question string) bool {q.savePendens(r); r.questions <- ask{Text: question}; return <-r.answers == "y"}
q.choose = func(text string, opts []string) string {q.dropPendens(); r.questions <- ask{Text: text, Options: opts}; return <-r.answers}; return r }
// addTurn: ход — сразу в сеанс, в задание и в диалог — как после чтения сеанса (shown)
func (r *job) addTurn(q *Medium, t Turn) {
if err := arca.AppendFile(q.seans(q.cur), q.record(t)); err != nil {log.Print(err)}
if vs, err := format.Parse(t.Answer); err == nil && !t.Error {t.Answer, _ = shown(vs)}
r.turns, q.turns = append(r.turns, t), append(q.turns, t) }
// runPreds: предикации строки по очереди, на каждую — ход; first — значение первой уже идёт (продолжение снимка, Contin);
// в конце нераспознанное — в ignor.epi как есть, нечитаемое — строкой; снимка больше нет
func (q *Medium) runPreds(r *job, preds []string, first func() (format.Value, error)) {
if len(q.reload) > 0 {q.reloadFrames()}
for i, p := range preds {
	r.rest = preds[i:]
	var v format.Value
	var err error
	if i == 0 && first != nil {v, err = first()} else {v, err = q.in.Run(p, q.env)}
	if len(q.reload) > 0 {q.reloadFrames()}
	t := Turn{Pred: p, Answer: v.String(), Frames: append([]string(nil), q.in.Used...)}
	if err != nil {t.Answer, t.Error = err.Error(), true}
	r.addTurn(q, t)}
for _, u := range q.in.Unknown[min(r.known, len(q.in.Unknown)):] {
	line := u
	if _, err := format.Parse(u); err != nil {line = format.Value{Kind: format.String, Text: u}.String()}
	if e := arca.AppendFile(q.ignor(), line+"\n"); e != nil {log.Print(e)}}
q.dropPendens()
r.done <- r.turns }
// savePendens: снимок машины перед вопросом — в pendens.uic моделями: тема, сеанс, предикация с вопросом и оставшиеся в строке (Rest), сколько нераспознанного было до задания (Known), затем машина (Snap);
// вопрос не на границе записи — снимка нет, файл убирается
func (q *Medium) savePendens(r *job) {
var rest []format.Value
for _, p := range r.rest {rest = append(rest, format.Value{Kind: format.String, Text: p})}
head := []disp.Model{{L: "Thema", R: format.Value{Kind: format.String, Text: q.theme}.String()}, {L: "Seans", R: format.Value{Kind: format.String, Text: q.cur}.String()}, {L: "Rest", R: format.Canon(rest)}, {L: "Known", R: strconv.Itoa(r.known)}}
ms, ok, err := q.in.Snap(q.env, head, q.gauss)
if err == nil && ok {err = arca.WriteLines(q.pendensPath(), disp.ModelsText(ms, nil))}
if err != nil {log.Printf("pendens.uic: %v", err)}
if !ok || err != nil {q.dropPendens()} }
// gauss: гаусс-индекс номера n длиной w (Gindx)
func (q *Medium) gauss(n, w int) (string, error) {
v, err := q.core.Invoke("Gindx", []format.Value{{Kind: format.Integer, Text: strconv.Itoa(n)}, {Kind: format.Literal, Text: "@none"}, {Kind: format.Integer, Text: strconv.Itoa(w)}}, q.cenv)
if err != nil {return "", err}
if v.Kind != format.String {return "", fmt.Errorf("Gindx: не индекс: %s", v)}; return v.Text, nil }
// dropPendens: снимка нет
func (q *Medium) dropPendens() {
if err := arca.Remove(q.pendensPath()); err != nil && !os.IsNotExist(err) {log.Print(err)} }
// resumePendens: при запуске — снимок той же темы и сеанса: машина восстанавливается, вопрос задаётся снова, строка выполняется дальше; нет или не восстановился — false
func (q *Medium) resumePendens() bool {
ms, _, err := readModelsAt(q.pendensPath())
if err != nil || len(ms) == 0 {if err != nil {log.Print(err); q.dropPendens()}; return false}
head := map[string][]format.Value{}
for _, m := range ms[:min(4, len(ms))] {head[m.L], _ = format.Parse(m.R)}
var thema, seans string
var rest []string
known := 0
if t := head["Thema"]; len(t) == 1 {thema = t[0].Text}
if t := head["Seans"]; len(t) == 1 {seans = t[0].Text}
for _, t := range head["Rest"] {rest = append(rest, t.Text)}
if t := head["Known"]; len(t) == 1 {known, _ = strconv.Atoi(t[0].Text)}
if !format.SameTerm(thema, q.theme) || seans != q.cur || len(rest) == 0 || q.closed {log.Print("pendens.uic не к этому сеансу"); q.dropPendens(); return false}
if err := q.in.Restit(ms[4:], q.env); err != nil {log.Printf("pendens.uic: %v", err); q.dropPendens(); return false}
r := q.newJob(known)
q.pPred = strings.Join(rest, " . ")
go q.runPreds(r, rest, q.in.Contin)
q.wait(r); return true }
// wait: следующий вопрос или результат
func (q *Medium) wait(r *job) Reply {
select {
case a := <-r.questions:
	q.pending, q.pQuest, q.pOpts, q.pRest = r, a.Text, a.Options, strings.Join(r.rest, " . ")
	q.saveState(); return Reply{Question: a.Text, Options: a.Options}
case ts := <-r.done:
	q.pending, q.pPred, q.pQuest, q.pOpts, q.pRest = nil, "", "", nil, ""
	q.saveState(); return Reply{Turns: ts}} }
// interrupted: вопрос, который ждал ответа, когда сервер остановили, — в сеанс ошибкой «прервано перезапуском»: сделанное до вопроса уже записано,
// предикация и оставшиеся в строке не выполняются молча — их можно ввести снова (↑)
func (q *Medium) interrupted(rest, quest string) {
if !q.annal(Turn{Pred: rest, Answer: "прервано перезапуском сервера на вопросе: " + quest, Error: true}) {log.Printf("сеанс %s закрыт — прерванное не записано: %s", q.cur, rest)} }
// annal: ход вне задания — в сеанс и в диалог (прерванное; правки из интерфейса — спутник, ситуация, тема: хроника действий, без содержания); сеанса нет или закрыт — false
func (q *Medium) annal(t Turn) bool {
if q.cur == "" || q.closed {return false}
if err := arca.AppendFile(q.seans(q.cur), q.record(t)); err != nil {log.Print(err); return false}
if vs, err := format.Parse(t.Answer); err == nil && !t.Error {t.Answer, _ = shown(vs)}
q.turns = append(q.turns, t); return true }
// state: темы, сеансы, диалог, ожидающий вопрос (страницу можно перезагрузить, не потеряв его) и типы спутников
func (q *Medium) state() map[string]any {
ss, err := q.list()
if err != nil {log.Print(err)}
ts, err := q.themes()
if err != nil {log.Print(err)}; return map[string]any{
	"themes": ts, "theme": q.theme, "satTypes": satTypes,
	"seanses": ss, "current": q.cur, "closed": q.closed, "turns": q.turns,
	"pending": map[string]any{"pred": q.pPred, "question": q.pQuest, "options": q.pOpts}, "dies": q.diesNow(),} }
// diesNow: сегодня в шапке — день года и день от нулевого дня Nuld записью Гаусса (Gdata); Nuld — для подсказки; не вычислилось — ошибка
func (q *Medium) diesNow() map[string]any {
nd := nuldDefault
if v, ok := epiParam(q.statePath(), nuldName); ok && len(v) == 1 {nd = v[0].Text}
none := format.Value{Kind: format.Literal, Text: "@none"}
v, err := q.core.Invoke("Gdata", []format.Value{none, none, none}, q.cenv)
if err != nil {return map[string]any{"nuld": nd, "err": err.Error()}}
if v.Kind != format.Array || len(v.Items) != 2 {return map[string]any{"nuld": nd, "err": "Gdata: не [ день года  день от Nuld ]"}}; return map[string]any{"nuld": nd, "g": []string{v.Items[0].Text, v.Items[1].Text}} }
// shown: ответ хода, как его показывает лента — одна строка — её текст, ошибка «mistk "текст"» — текст и флаг ошибки, прочее — каноническая запись
func shown(a []format.Value) (string, bool) {
switch {
case len(a) == 2 && a[0].Text == "mistk" && a[1].Kind == format.String: return a[1].Text, true
case len(a) == 1 && a[0].Kind == format.String: return a[0].Text, false}; return format.Canon(a), false }
