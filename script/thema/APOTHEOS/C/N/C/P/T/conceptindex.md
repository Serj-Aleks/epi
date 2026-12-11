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
	for _, a := range disp.ReadLink(path, "Alias") {al[strings.ToLower(a)] = name}; return nil})
for w, n := range al {if _, ok := idx[w]; !ok {idx[w] = n}}; return idx }
```
[[ConceptName]] [[ReadLink]] [[Walk]]
