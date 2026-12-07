```
// writeParam: параметр концепта path — модель «Параметр : предикация» (пустое значение — «Параметр :»); есть — меняется на месте с прежним индексом, нет — новая в конце; повтор параметра убирается
func (q *Medium) writeParam(path, param string, pred []format.Value) error {
var lines []string
if b, err := arca.Read(path); err == nil {if lines, err = disp.ConceptLines(b); err != nil {return fmt.Errorf("%s: %w", path, err)}} else if !os.IsNotExist(err) {return err}
text := strings.TrimRight(param + " : " + strings.ReplaceAll(format.Canon(pred), "\n", " . "), " ")
found := false
out := lines[:0]
for _, l := range lines {if disp.IsParam(l) && format.SameTerm(disp.LineKey(l), param) {if found {continue}; l, found = text, true}; out = append(out, l)}
if !found {out = append(out, text)}; return q.writeParamLines(path, out) }
```
[[Canon]] [[ConceptLines]] [[IsParam]] [[LineKey]] [[Medium]] [[Read]] [[SameTerm]] [[Value]] [[WriteParamLines]]
