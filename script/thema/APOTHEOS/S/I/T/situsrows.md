```
// SitusRows: ситуации процесса — модели «l- номер» / «r- объект препозиция объект» (вне Corpus): строки номер, объект, препозиция, объект
func SitusRows(ms []Model) [][4]string {
var out [][4]string
for _, m := range ms {
	l, r, err := m.slots()
	if err != nil || len(l) != 1 || l[0].Kind != format.Integer || len(r) != 3 {continue}
	out = append(out, [4]string{l[0].Text, r[0].Text, r[1].Text, r[2].Text})}; return out }
```
[[Kind]] [[Model]] [[Slots]]
