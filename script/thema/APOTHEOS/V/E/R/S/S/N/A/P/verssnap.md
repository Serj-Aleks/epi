```
// versSnap: версия концепта path в сеансе seans с отметкой nota; force — и без изменений (vers); ответ — номер версии, пусто — не изменились ни содержимое, ни имя
func (q *Medium) versSnap(path, seans, nota string, force bool) (string, error) {
gid := setting(path, gidName)
if gid == "" {return "", fmt.Errorf("у концепта %s нет Gid", disp.ConceptName(path, ""))}
vs, hash := q.versList(q.versDir(gid)), versHash(path)
if len(vs) > 0 && !force {
	f := filepath.Join(q.versDir(gid), vs[len(vs)-1], "versio.epi")
	h, _ := epiParam(f, "Hash")
	nm, _ := epiParam(f, "Nomen")
	if len(h) == 1 && h[0].Text == hash && len(nm) == 1 && nm[0].Text == disp.ConceptName(path, "") {return "", nil}}
n, err := q.gauss(len(vs), 3)
if err != nil {return "", err}
dir := filepath.Join(q.versDir(gid), n)
for _, f := range conceptFiles(path, path) {
	rel, _ := filepath.Rel(filepath.Dir(path), f[0])
	if err := arca.CopyFile(f[0], filepath.Join(dir, rel)); err != nil {return "", err}}
meta := []string{"Nomen : " + format.Canon([]format.Value{{Kind: format.String, Text: disp.ConceptName(path, "")}}),
	"Seans : " + format.Canon([]format.Value{{Kind: format.String, Text: seans}}),
	"Tempus : " + format.Canon([]format.Value{{Kind: format.String, Text: time.Now().Format("2006-01-02 15:04")}}),
	"Hash : " + format.Canon([]format.Value{{Kind: format.String, Text: hash}})}
if nota != "" {meta = append(meta, "Nota : "+format.Canon([]format.Value{{Kind: format.String, Text: nota}}))}
return n, arca.WriteLines(filepath.Join(dir, "versio.epi"), meta) }
```
[[Canon]] [[ConceptFiles]] [[ConceptName]] [[CopyFile]] [[EpiParam]] [[Gauss]] [[GidName]] [[Kind]] [[Medium]] [[Setting]] [[Value]] [[VersDir]] [[VersHash]] [[VersList]] [[WriteLines]]
