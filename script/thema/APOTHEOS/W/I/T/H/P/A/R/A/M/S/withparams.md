```
// withParams: параметры ps в модели ms — модель того же имени заменяется на месте (индекс прежний), новая — в конце
func withParams(ms, ps []disp.Model) []disp.Model {
for _, p := range ps {
	found := false
	for i := range ms {if format.SameTerm(ms[i].L, p.L) {ms[i].R, found = p.R, true; break}}
	if !found {ms = append(ms, p)}}; return ms }
```
[[Model]] [[SameTerm]]
