```
// moveInverse: у связи param концепт frame ссылался на old, теперь на now — обратные списки в памяти (тема; корни — Radix на корень)
func (q *Medium) moveInverse(param, frame string, old, now []string) {
l := format.Key(param)
if q.inv[l] == nil {q.inv[l] = map[string][]string{}}
put := func(m map[string][]string, t string, on bool) {
	k := strings.ToLower(t)
	if on {if !has(m[k], frame) {m[k] = append(m[k], frame); sort.Strings(m[k])}; return}
	m[k] = without(m[k], frame)}
for _, t := range old {if !has(now, t) {put(q.inv[l], t, false); if l == "Radix" && q.rinv != nil && q.cidx[strings.ToLower(t)] == "" {put(q.rinv, t, false)}}}
for _, t := range now {put(q.inv[l], t, true); if l == "Radix" && q.rinv != nil && q.cidx[strings.ToLower(t)] == "" {put(q.rinv, t, true)}} }
```
[[Has]] [[Key]] [[Medium]] [[Without]]
