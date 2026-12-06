```
// versList: версии концепта с Gid gid по порядку — номера (гаусс-индексы, порядок — по значению: gidNum)
func (q *Medium) versList(gid string) []string {
es, err := arca.Catalog(q.versDir(gid))
if err != nil {return nil}
var out []string
num := map[string]int{}
for _, e := range es {if e.IsDir() {if n, err := q.gidNum(e.Name()); err == nil {out = append(out, e.Name()); num[e.Name()] = n}}}
sort.Slice(out, func(i, j int) bool {return num[out[i]] < num[out[j]]}); return out }
```
[[Catalog]] [[GidNum]] [[Medium]] [[VersDir]]
