```
// writeLocus: Концепт.Locus : путь — концепт со спутниками, img/<имя>.* и картинками контента переезжает в папку темы
// путь — внутри темы, не в prtcl и img, файла с тем же именем там нет; Locus в файл не пишется, связи по имени не меняются
// картинки контента: остались ли в старой папке другие концепты — копируются, нет — переезжают; пустые папки убираются
func (q *Medium) writeLocus(frame string, pred []format.Value) error {
src := q.conceptPath(frame)
if src == "" || q.locus(src) == "" {return fmt.Errorf("Locus: нет концепта темы %s", frame)}
loc := strings.Trim(strings.ReplaceAll(strings.Trim(format.Canon(pred), `" `), " ", ""), "/")
parts := strings.Split(loc, "/")
for _, s := range parts {if s == "" || s == "." || s == ".." || strings.EqualFold(s, "prtcl") || strings.EqualFold(s, "img") {return fmt.Errorf("Locus: путь %q не годится — внутри темы, без prtcl, img и ..", loc)}}
dir := filepath.Join(append([]string{q.themaDir()}, parts...)...)
dst := filepath.Join(dir, filepath.Base(src))
if dst == src {return nil}
if arca.Exists(dst) {return fmt.Errorf("Locus: в %s уже есть %s", loc, filepath.Base(src))}
old := filepath.Dir(src)
files := conceptFiles(src, dst)
for _, t := range []string{"md", "html"} {if b, err := arca.Read(strings.TrimSuffix(src, ".uic") + "." + t); err == nil {for _, m := range reImg.FindAllStringSubmatch(string(b), -1) {f := m[1] + m[2]; if f == filepath.Base(f) && arca.Exists(filepath.Join(old, "img", f)) {files = append(files, [2]string{filepath.Join(old, "img", f), filepath.Join(dir, "img", f)})}}}}
alone := true
if es, err := arca.Catalog(old); err == nil {for _, e := range es {if strings.HasSuffix(e.Name(), ".uic") && e.Name() != filepath.Base(src) {alone = false}}}
for i, f := range files {
	if arca.Exists(f[1]) {continue}
	if err := arca.MkDir(filepath.Dir(f[1])); err != nil {return err}
	if i > 0 && !alone && strings.Contains(f[0], string(filepath.Separator)+"img"+string(filepath.Separator)) && !strings.HasPrefix(filepath.Base(f[0]), strings.TrimSuffix(filepath.Base(src), ".uic")+".") {if err := arca.CopyFile(f[0], f[1]); err != nil {return err}; continue}
	if err := arca.Move(f[0], f[1]); err != nil {return err}}
for d := filepath.Join(old, "img"); ; d = filepath.Dir(d) {if d == q.themaDir() || arca.Remove(d) != nil && d != filepath.Join(old, "img") {break}}
q.cidx[strings.ToLower(strings.TrimSuffix(filepath.Base(dst), ".uic"))] = dst; return nil }
```
[[Canon]] [[Catalog]] [[ConceptFiles]] [[ConceptPath]] [[CopyFile]] [[Exists]] [[Locus]] [[Medium]] [[MkDir]] [[Move]] [[Read]] [[ReImg]] [[Remove]] [[ThemaDir]] [[Value]]
