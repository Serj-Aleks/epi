```
// writeLink: прямой список связи у frame; обратные — в памяти (moveInverse); цели, которой нет, заводится пустой концепт (в теме или корень в lexic),
// strict — не заводится (ссылки контента); Radix на себя — ошибка; у системного фрейма (sdict) — в концепт темы
func (q *Medium) writeLink(frame, param string, pred []format.Value, root string, strict bool) error {
if format.SameTerm(param, "Radix") {for _, n := range format.Names(pred) {if format.SameTerm(n, frame) {return fmt.Errorf("%s не может быть своим корнем", frame)}}}
path := q.conceptPath(frame)
if path == "" || q.inSdict(path) {path = q.conceptFile(frame)}
old, d := disp.ReadLink(path, param), format.Names(pred)
if err := q.writeLists(path, param, d); err != nil {return err}
q.known(path)
f := disp.ConceptName(path, "")
for _, t := range d {
	tp := q.targetPath(root, t)
	if !arca.Exists(tp) && !strict {if err := arca.WriteLines(tp, nil); err != nil {return err}}
	if arca.Exists(tp) {q.known(tp)}}
q.moveInverse(param, f, old, d); return nil }
```
[[ConceptFile]] [[ConceptName]] [[ConceptPath]] [[Exists]] [[InSdict]] [[Known]] [[Medium]] [[MoveInverse]] [[Names]] [[ReadLink]] [[SameTerm]] [[TargetPath]] [[Value]] [[WriteLines]] [[WriteLists]]