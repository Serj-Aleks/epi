// epi/script/infra/prtcl.go
package main
import ("fmt"; "log"; "os"; "path/filepath"; "strconv"; "strings"; "epi/script/disp"; "epi/script/format")
// протокол темы: сеансы, ignor, запись шагов диалога, интерпретация с вопросами в браузер, состояние
// ignor, seans: файлы протокола темы
func (q *Medium) ignor() string            { return filepath.Join(q.themaDir(), "prtcl", "ignor.uic") }
func (q *Medium) seans(name string) string { return filepath.Join(q.themaDir(), "prtcl", name) }
// list: сеансы протокола, новые первыми; закрытый — файл только для чтения — системный фрейм Seans (пары «имя, закрыт»)
func (q *Medium) list() ([]SeansRow, error) {
if q.theme == "" {return nil, nil}
v, err := q.core.Invoke("Seans", []format.Value{{Kind: format.String, Text: q.theme}}, q.cenv)
if err != nil {return nil, err}
var ss []SeansRow
for _, p := range v.Items {if len(p.Items) == 2 {ss = append(ss, SeansRow{Name: p.Items[0].Text, Closed: p.Items[1].Text == "@true"})}}; return ss, nil }
// switchTo: сделать сеанс текущим; строки сеанса — модели «[ предикация ] -> интерпретация», диалог показывается
// каким был, заново не выполняется; ошибка отмечена «-> !»; строка, которую грамматика не читает, — как текст с ошибкой
func (q *Medium) switchTo(name string) error {
st, err := os.Stat(q.seans(name))
if err != nil {return err}
b, err := os.ReadFile(q.seans(name))
if err != nil {return err}
text, errLines := q.bangs(string(b))
var turns []Turn
vs, err := format.Parse(text)
if err != nil {
	vs = nil
	for i, l := range strings.Split(text, "\n") {
		if strings.TrimSpace(l) == "" {continue}
		if ls, err := format.Parse(l); err == nil && len(ls) == 3 && ls[1].Kind == format.Op && ls[1].Text == "->" {ls[0].Line, ls[2].Line = i+1, i+1; vs = append(vs, ls...); continue}
		p, a, _ := strings.Cut(l, " -> ")
		vs = append(vs, format.Value{Kind: format.String, Text: strings.TrimSpace(strings.TrimSuffix(strings.TrimPrefix(strings.TrimSpace(p), "["), "]")), Line: i + 1}, format.Value{Kind: format.Op, Text: "->"}, format.Value{Kind: format.String, Text: "строка не читается грамматикой: " + a, Line: i + 1})
		errLines[i+1] = true}}
for i := 0; i+2 < len(vs); i += 3 {
	if vs[i+1].Kind != format.Op || vs[i+1].Text != "->" {return fmt.Errorf("%s: строка %d: ожидалась модель «[ … ] -> …»", name, vs[i].Line)}
	t := Turn{Pred: vs[i].Text, Answer: vs[i+2].String()}
	if vs[i].Kind == format.Array {t.Pred = format.Canon(vs[i].Items)}
	if vs[i+2].Kind == format.String {t.Answer = vs[i+2].Text}
	t.Error = errLines[vs[i+2].Line]
	turns = append(turns, t)}
q.cur, q.closed, q.turns = name, st.Mode().Perm()&0200 == 0, turns; q.saveState(); return nil }
// newSeans: открыть сеанс — имя даёт системный фрейм Novus (seans-<сегодня>.uic); в тот же день сеанс продолжается
func (q *Medium) newSeans() error {
v, err := q.core.Invoke("Novus", []format.Value{{Kind: format.Integer, Text: "0"}}, q.cenv)
if err != nil || v.Kind != format.String {return fmt.Errorf("системный фрейм Novus (имя сеанса) не ответил: %v", err)}
name := v.Text
if st, err := os.Stat(q.seans(name)); err == nil {if st.Mode().Perm()&0200 == 0 {return fmt.Errorf("сеанс %s сегодня уже закрыт; его можно открыть для чтения", name)}} else if err := os.WriteFile(q.seans(name), nil, 0644); err != nil {return err}; return q.switchTo(name) }
// record: шаг диалога строкой сеанса «[ предикация ] -> интерпретация» — системный фрейм Versus (нечитаемое и ошибка — строками, ошибка с «!»); не ответил — строка как есть (в журнал)
func (q *Medium) record(t Turn) string {
e := "@false"
if t.Error {e = "@true"}
v, err := q.core.Invoke("Versus", []format.Value{{Kind: format.String, Text: t.Pred}, {Kind: format.String, Text: t.Answer}, {Kind: format.Literal, Text: e}}, q.cenv)
if err != nil || v.Kind != format.String {log.Printf("Versus: %v", err); return t.Pred + " -> " + t.Answer + "\n"}; return v.Text }
// bangs: номера строк сеанса с ошибкой «-> !» и текст без этого знака (в ASON «!» не токен) — системный фрейм Lapsus; не ответил — текст как есть (в журнал)
func (q *Medium) bangs(s string) (string, map[int]bool) {
m := map[int]bool{}
v, err := q.core.Invoke("Lapsus", []format.Value{{Kind: format.String, Text: s}}, q.cenv)
if err != nil || len(v.Items) != 2 {log.Printf("Lapsus: %v", err); return s, m}
for _, n := range v.Items[1].Items {if i, err := strconv.Atoi(n.Text); err == nil {m[i] = true}}; return v.Items[0].Text, m }
// appendFile: дописать текст в файл
func appendFile(path, text string) error {
f, err := os.OpenFile(path, os.O_APPEND|os.O_CREATE|os.O_WRONLY, 0644)
if err != nil {return err}
if _, err := f.WriteString(text); err != nil {f.Close(); return err}; return f.Close() }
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
// newJob: задание — вопросы диспетчера (Ask, choose) уходят в браузер; перед вопросом на границе записи — снимок машины в pendens.json (savePendens),
// вопрос из Go-кода (выбор, нечитаемое) — снимка нет; known — сколько нераспознанного было до задания
func (q *Medium) newJob(known int) *job {
r := &job{questions: make(chan ask), answers: make(chan string), done: make(chan []Turn, 1), known: known}
q.in.Ask = func(question string) bool {q.savePendens(r); r.questions <- ask{Text: question}; return <-r.answers == "y"}
q.choose = func(text string, opts []string) string {q.dropPendens(); r.questions <- ask{Text: text, Options: opts}; return <-r.answers}; return r }
// addTurn: ход — в задание, в диалог и сразу в сеанс
func (r *job) addTurn(q *Medium, t Turn) {
r.turns, q.turns = append(r.turns, t), append(q.turns, t)
if err := appendFile(q.seans(q.cur), q.record(t)); err != nil {log.Print(err)} }
// runPreds: предикации строки по очереди, на каждую — ход; first — значение первой уже идёт (продолжение снимка, Contin);
// в конце нераспознанное — в ignor.uic как есть, нечитаемое — строкой; снимка больше нет
func (q *Medium) runPreds(r *job, preds []string, first func() (format.Value, error)) {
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
	if e := appendFile(q.ignor(), line+"\n"); e != nil {log.Print(e)}}
q.dropPendens()
r.done <- r.turns }
// savePendens: снимок машины перед вопросом — в pendens.uic моделями: тема, сеанс, предикация с вопросом и оставшиеся в строке (Rest), сколько нераспознанного было до задания (Known), затем машина (Snap);
// вопрос не на границе записи — снимка нет, файл убирается
func (q *Medium) savePendens(r *job) {
var rest []format.Value
for _, p := range r.rest {rest = append(rest, format.Value{Kind: format.String, Text: p})}
head := []disp.Model{{L: "Thema", R: format.Value{Kind: format.String, Text: q.theme}.String()}, {L: "Seans", R: format.Value{Kind: format.String, Text: q.cur}.String()}, {L: "Rest", R: format.Canon(rest)}, {L: "Known", R: strconv.Itoa(r.known)}}
ms, ok, err := q.in.Snap(q.env, head, q.gauss)
if err == nil && ok {err = writeLines(q.pendensPath(), disp.ModelsText(ms, nil))}
if err != nil {log.Printf("pendens.uic: %v", err)}
if !ok || err != nil {q.dropPendens()} }
// gauss: гаусс-индекс номера n длиной w (Gindx)
func (q *Medium) gauss(n, w int) (string, error) {
v, err := q.core.Invoke("Gindx", []format.Value{{Kind: format.Integer, Text: strconv.Itoa(n)}, {Kind: format.Literal, Text: "@none"}, {Kind: format.Integer, Text: strconv.Itoa(w)}}, q.cenv)
if err != nil {return "", err}
if v.Kind != format.String {return "", fmt.Errorf("Gindx: не индекс: %s", v)}; return v.Text, nil }
// dropPendens: снимка нет
func (q *Medium) dropPendens() {
if err := os.Remove(q.pendensPath()); err != nil && !os.IsNotExist(err) {log.Print(err)} }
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
t := Turn{Pred: rest, Answer: "прервано перезапуском сервера на вопросе: " + quest, Error: true}
if q.closed {log.Printf("сеанс %s закрыт — прерванное не записано: %s", q.cur, rest); return}
if err := appendFile(q.seans(q.cur), q.record(t)); err != nil {log.Print(err); return}
q.turns = append(q.turns, t) }
// state: темы, сеансы, диалог, ожидающий вопрос (страницу можно перезагрузить, не потеряв его) и типы спутников
func (q *Medium) state() map[string]any {
ss, err := q.list()
if err != nil {log.Print(err)}
ts, err := q.themes()
if err != nil {log.Print(err)}; return map[string]any{
	"themes": ts, "theme": q.theme, "satTypes": satTypes,
	"seanses": ss, "current": q.cur, "closed": q.closed, "turns": q.turns,
	"pending": map[string]any{"pred": q.pPred, "question": q.pQuest, "options": q.pOpts},} }
