```
// versHash: отпечаток содержимого концепта path — файлы по имени, содержимое (sha256)
func versHash(path string) string {
h := sha256.New()
fs := conceptFiles(path, path)
sort.Slice(fs, func(i, j int) bool {return fs[i][0] < fs[j][0]})
for _, f := range fs {
	b, err := arca.Read(f[0])
	if err != nil {continue}
	rel, _ := filepath.Rel(filepath.Dir(path), f[0])
	fmt.Fprintf(h, "%s\n%d\n", filepath.ToSlash(rel), len(b)); h.Write(b)}
return hex.EncodeToString(h.Sum(nil)) }
```
[[ConceptFiles]] [[Read]]
