```
// themes: имена тем по алфавиту
func (q *Medium) themes() ([]string, error) {
es, err := arca.Catalog(q.themaRoot())
if os.IsNotExist(err) {return nil, nil}
if err != nil {return nil, err}
var ts []string
for _, e := range es {if e.IsDir() {ts = append(ts, e.Name())}}
sort.Slice(ts, func(i, j int) bool {return q.aLess(ts[i], ts[j])}); return ts, nil }
```
[[ALess]] [[Catalog]] [[Medium]] [[ThemaRoot]]
