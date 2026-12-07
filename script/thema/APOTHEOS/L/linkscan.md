```
// linkScan: прямые списки связей в тексте концепта — связь → имена; разбирается только правый слот связи (модели «l-<g> Связь» / «r-<g> A B» — слот без скобок, или «r-<g> [ A B ]»)
func linkScan(b []byte) map[string][]string {
out := map[string][]string{}
ls := strings.Split(string(b), "\n")
for i := 0; i+1 < len(ls); i++ {
	g, k, ok := strings.Cut(ls[i], " ")
	if !ok || !strings.HasPrefix(g, "l-") {continue}
	if _, link := (&Medium{}).linkRoot(strings.TrimSpace(k)); !link {continue}
	r, ok := strings.CutPrefix(ls[i+1], "r-"+g[2:])
	if !ok {continue}
	vs, err := format.Parse(r)
	if err != nil || len(vs) == 0 {continue}
	if vs[0].Kind == format.Array {vs = vs[:1]}
	out[format.Key(strings.TrimSpace(k))] = format.Names(vs)}; return out }
```
[[Key]] [[Kind]] [[LinkRoot]] [[Medium]] [[Names]] [[Parse]]