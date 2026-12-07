```
// conceptIndex: слово → имя концепта в папке root (имя — из файла, синонимы — Alias); своё имя концепта важнее чужого синонима
func conceptIndex(root string) map[string]string {
idx, al := map[string]string{}, map[string]string{}
arca.Walk(root, func(path string, d os.DirEntry, err error) error {
	if err != nil {return nil}
	if d.IsDir() && d.Name() == "prtcl" {return filepath.SkipDir}
	if d.IsDir() || !strings.HasSuffix(path, ".uic") {return nil}
	name := disp.ConceptName(path, root)
	idx[strings.ToLower(name)] = name
	b, err := arca.Read(path)
	if err != nil {return nil}
	for _, l := range strings.Split(string(b), "\n") {
		if !disp.IsParam(l) || !format.SameTerm(disp.LineKey(l), "Alias") {continue}
		vs, err := format.Parse(strings.TrimSpace(l[strings.Index(l, ":")+1:]))
		if err != nil {continue}
		for _, v := range vs {
			if v.Kind == format.Array {for _, it := range v.Items {al[strings.ToLower(it.Text)] = name}} else {al[strings.ToLower(v.Text)] = name}}}; return nil})
for w, n := range al {if _, ok := idx[w]; !ok {idx[w] = n}}; return idx }
```
[[ConceptName]] [[IsParam]] [[Kind]] [[LineKey]] [[Parse]] [[Read]] [[SameTerm]] [[Walk]]
