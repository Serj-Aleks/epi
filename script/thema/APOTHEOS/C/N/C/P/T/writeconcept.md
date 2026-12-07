```
// writeConcept: «Фрейм.l-OOT : …» / «Фрейм.r-OOT : …» — слот модели (writeSlot); иначе параметр фрейма автора строкой в файле концепта (темы или корня lexic/radix) — у системного фрейма (sdict) в концепт темы, повторное определение заменяет строку; синонимы — группа
func (q *Medium) writeConcept(frame, param string, pred []format.Value) error {
if q.theme == "" {return nil}
if format.SameTerm(param, gidName) {q.reload = append(q.reload, frame); return fmt.Errorf("Gid выдаёт система при рождении концепта; он не меняется")}
if side, g, ok := disp.ModelSlot(param); ok {return q.writeSlot(frame, side, g, pred)}
if root, ok := q.linkRoot(param); ok {return q.writeLink(frame, param, pred, root, false)}
if format.SameTerm(param, "Rank") {return q.writeRank(frame, pred)}
if format.SameTerm(param, "Locus") {return q.writeLocus(frame, pred)}
path := q.conceptPath(frame)
if path == "" || q.inSdict(path) {path = q.conceptFile(frame)}
if !format.SameTerm(param, "Alias") {q.known(path); return q.writeParam(path, param, pred)}
old := disp.ReadLink(path, "Alias")
if err := q.writeParam(path, "Alias", pred); err != nil {return err}
q.known(path); return q.syncAlias(frame, old, format.Names(pred)) }
```
[[ConceptFile]] [[ConceptPath]] [[GidName]] [[InSdict]] [[Known]] [[LinkRoot]] [[Medium]] [[ModelSlot]] [[Names]] [[ReadLink]] [[SameTerm]] [[SyncAlias]] [[Value]] [[Writelink]] [[WriteLocus]] [[WriteParam]] [[WriteRank]] [[WriteSlot]]
