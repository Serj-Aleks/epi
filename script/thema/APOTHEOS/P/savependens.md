```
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
```
[[Canon]] [[DropPendens]] [[Gauss]] [[Job]] [[Kind]] [[Medium]] [[Model]] [[ModelsText]] [[PendensPath]] [[Snap]] [[Value]] [[Value-string]] [[WriteLines]]