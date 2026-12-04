```
// define: определение r термина name в json концепта name — «Термин : [ правые части ]» — системный фрейм Defin (строка-значение становится списком, повтор не пишется)
func (q *Medium) define(name, r string) error {
cp := q.cidx[strings.ToLower(name)]
if cp == "" {return fmt.Errorf("концепта %s в теме нет", name)}
_, err := q.core.Invoke("Defin", []format.Value{{Kind: format.String, Text: q.satJson(cp)}, {Kind: format.String, Text: name}, {Kind: format.String, Text: r}}, q.cenv); return err }
```
[[Invoke]] [[Kind]] [[Medium]] [[SatJson]] [[Value]]