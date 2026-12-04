```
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
```
[[Contin]] [[DropPendens]] [[Medium]] [[NewJob]] [[Parse]] [[PendensPath]] [[ReadModelsAt]] [[Restit]] [[RunPreds]] [[SameTerm]] [[Value]] [[Wait]]
