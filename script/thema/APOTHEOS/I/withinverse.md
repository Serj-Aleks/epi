```
// withInverse: строки параметров концепта name для линзы ⊞ — у связи за прямым списком вычисленный обратный «Связь : [ прямой ] [ обратный ]», связь только с обратным — «Связь : [] [ обратный ]»; системный фрейм — как есть
func (q *Medium) withInverse(name string, lines []string, sys bool) []string {
if sys {return lines}
seen := map[string]bool{}
for i, l := range lines {
	k := disp.LineKey(l)
	if _, ok := q.linkRoot(k); !ok || !disp.IsParam(l) {continue}
	seen[format.Key(k)] = true
	if inv := q.invOf(k, name); len(inv) > 0 {lines[i] = l + " " + listBlock(inv).String()}}
for _, k := range linkOrder {if inv := q.invOf(k, name); !seen[k] && len(inv) > 0 {lines = append(lines, k+" : [] "+listBlock(inv).String())}}; return lines }
```
[[InvOf]] [[IsParam]] [[Key]] [[LineKey]] [[LinkOrder]] [[LinkRoot]] [[ListBlock]] [[Medium]] [[Value-string]]