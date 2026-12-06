```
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
	t := Turn{Pred: vs[0].Text, Answer: format.Canon(vs[2:])}
	if vs[0].Kind == format.Array {t.Pred = format.Canon(vs[0].Items)}
	switch a := vs[2:]; {
	case len(a) == 2 && a[0].Text == "mistk" && a[1].Kind == format.String: t.Answer, t.Error = a[1].Text, true
	case len(a) == 1 && a[0].Kind == format.String: t.Answer = a[0].Text}
	turns = append(turns, t)}
q.cur, q.closed, q.turns = name, st.Mode().Perm()&0200 == 0, turns; q.saveState(); return nil }
```
[[Canon]] [[EpiLines]] [[Info]] [[Kind]] [[Medium]] [[Read]] [[SaveState]] [[Seans]] [[Turn]]
