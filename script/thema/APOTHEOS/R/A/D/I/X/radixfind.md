```
// radixFind: корни lexic/radix, в имени или синонимах которых все слова запроса (& — и); type — число концептов корня; больше — выше
func (q *Medium) radixFind(query string) []map[string]any {
ts := qterms(query)
out := []map[string]any{}
arca.Walk(filepath.Join(q.dir, "lexic", "radix"), func(p string, d os.DirEntry, err error) error {
	if err != nil || d.IsDir() || !strings.HasSuffix(p, ".uic") {return nil}
	name := disp.ConceptName(p, "")
	alias := disp.ReadLink(p, "Alias")
	head := strings.ToLower(name + " " + strings.Join(alias, " "))
	for _, t := range ts {if !strings.Contains(head, t) {return nil}}
	cs := q.rootInv(name)
	out = append(out, map[string]any{"name": name, "concepts": len(cs), "type": "концептов " + strconv.Itoa(len(cs))}); return nil})
sort.Slice(out, func(i, j int) bool {a, b := out[i]["concepts"].(int), out[j]["concepts"].(int); if a != b {return a > b}; return q.aLess(out[i]["name"].(string), out[j]["name"].(string))})
return out }
```
[[ALess]] [[ConceptName]] [[Medium]] [[Qterms]] [[ReadLink]] [[RootInv]] [[Walk]]
