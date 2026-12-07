```
// invIndex: обратные связи концептов files (имя → файл) — связь → цель (строчными) → кто ссылается, в алфавите
func invIndex(files map[string]string) map[string]map[string][]string {
inv := map[string]map[string][]string{}
for _, p := range files {
	b, err := arca.Read(p)
	if err != nil {continue}
	n := disp.ConceptName(p, "")
	for l, ts := range linkScan(b) {
		if inv[l] == nil {inv[l] = map[string][]string{}}
		for _, t := range ts {k := strings.ToLower(t); if !format.Has(inv[l][k], n) {inv[l][k] = append(inv[l][k], n)}}}}
for _, m := range inv {for _, ns := range m {sort.Strings(ns)}}; return inv }
```
[[ConceptName]] [[Has]] [[LinkScan]] [[Read]]
