```
// writeBody: тело фрейма «Фрейм : [ … ]» — моделями в файле концепта (toModels) и модель Corpus со списком их индексов; прежнее тело (модели по Corpus) убирается
func (q *Medium) writeBody(frame string, body []format.Value) error {
if q.theme == "" {return nil}
preds, err := disp.Split(format.Canon(body))
if err != nil {return err}
path := q.conceptFile(frame)
if err := q.setBody(path, frame, preds); err != nil {return err}; q.known(path); return nil }
```
[[Canon]] [[ConceptFile]] [[Known]] [[Medium]] [[SetBody]] [[Split]] [[Value]]
