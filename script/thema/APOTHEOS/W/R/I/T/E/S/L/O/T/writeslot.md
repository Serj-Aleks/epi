```
// writeSlot: слот side (l, r) модели g концепта темы frame — текстом предикации (в [ … ] — содержимое скобок: значение не вычисляется); новой модели — индекс g и место в конце Corpus;
// когда у моделей тела оба слота заполнены — фрейм перечитывается после предикации (reload)
func (q *Medium) writeSlot(frame, side, g string, pred []format.Value) error {
path := q.conceptPath(frame)
if path == "" || q.inSdict(path) {return fmt.Errorf("%s: нет концепта темы (системный фрейм sdict правится через репозиторий)", frame)}
ms, legacy, err := readModelsAt(path)
if err != nil {return err}
if len(pred) == 1 && pred[0].Kind == format.Array {pred = pred[0].Items}
text := strings.ReplaceAll(format.Canon(pred), "\n", " . ")
i := -1
for j := range ms {if ms[j].G == g {i = j}}
if i < 0 {
	_, cm := disp.CorpusOf(ms)
	if cm == nil {ms = append(ms, disp.Model{L: disp.CorpusKey, R: g})} else {cm.R = strings.TrimSpace(cm.R + " " + g)}
	ms = append(ms, disp.Model{G: g}); i = len(ms) - 1}
if side == "l" {ms[i].L = text} else {ms[i].R = text}
if err := q.writeModels(path, ms, legacy); err != nil {return err}
body, _ := disp.CorpusOf(ms)
for _, m := range ms {if _, ok := body[m.G]; ok && (m.L == "" || m.R == "") {return nil}}
q.reload = append(q.reload, frame); return nil }
```
[[Canon]] [[ConceptPath]] [[CorpusKey]] [[CorpusOf]] [[InSdict]] [[Kind]] [[Medium]] [[Model]] [[ReadModelsAt]] [[Value]] [[WriteModels]]
