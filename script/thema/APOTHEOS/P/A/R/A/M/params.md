```
// params: имена параметров для подбора в ⊞ — системные и те, что уже есть в концептах темы, в алфавите
func (q *Medium) params() []string {
seen, out := map[string]bool{}, []string{}
add := func(k string) {if l := strings.ToLower(k); !seen[l] {seen[l] = true; out = append(out, k)}}
for _, k := range sysParams {add(k)}
for _, p := range q.cidx {if b, err := arca.Read(p); err == nil {ls, _ := disp.ConceptLines(b); for _, l := range ls {if disp.IsParam(l) {add(disp.LineKey(l))}}}}
sort.Slice(out, func(i, j int) bool {return strings.ToLower(out[i]) < strings.ToLower(out[j])}); return out }
```
[[ConceptLines]] [[IsParam]] [[LineKey]] [[Medium]] [[Read]] [[SysParams]]
