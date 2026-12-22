// epi/script/infra/lexic.go
package main
import ("fmt"; "os"; "path/filepath"; "strings"; "epi/script/arca")
// лексикон: определения препозиций lexic/preposit (описания интерпретаторов — в sdict)
// frameFile: файл name в классе lexic/<theme> — поток предикаций .epi
func (q *Medium) frameFile(theme, name string) string {return q.epiPath(filepath.Join(q.dir, "lexic", theme), name) }
// loadPrepDefs: файлы препозиций .epi — определения автора, предикации (plus : +) в общем контексте; вопросов при загрузке нет
func (q *Medium) loadPrepDefs() error {
on, ak := q.in.OnPrepDef, q.in.Ask
q.in.OnPrepDef, q.in.Ask = nil, nil
defer func() { q.in.OnPrepDef, q.in.Ask = on, ak }()
root := filepath.Join(q.dir, "lexic", "preposit"); return arca.Walk(root, func(path string, d os.DirEntry, err error) error {
	if os.IsNotExist(err) {return nil}
	if err != nil || d.IsDir() || !strings.HasSuffix(path, ".epi") {return err}
	b, err := arca.Read(path)
	if err != nil {return err}
	text := string(b)
	if _, err := q.in.Run(text, q.env); err != nil {return fmt.Errorf("%s: %w", path, err)}; return nil}) }
