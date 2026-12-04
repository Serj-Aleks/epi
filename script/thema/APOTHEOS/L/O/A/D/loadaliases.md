```
// loadAliases: файлы препозиций .epi — алиасы автора, предикации (plus : +) в общем контексте; вопросов при загрузке нет
func (q *Medium) loadAliases() error {
on, ak := q.in.OnAlias, q.in.Ask
q.in.OnAlias, q.in.Ask = nil, nil
defer func() { q.in.OnAlias, q.in.Ask = on, ak }()
root := filepath.Join(q.dir, "lexic", "preposit"); return filepath.WalkDir(root, func(path string, d os.DirEntry, err error) error {
	if os.IsNotExist(err) {return nil}
	if err != nil || d.IsDir() || !strings.HasSuffix(path, ".epi") {return err}
	b, err := os.ReadFile(path)
	if err != nil {return err}
	text := string(b)
	if _, err := q.in.Run(text, q.env); err != nil {return fmt.Errorf("%s: %w", path, err)}; return nil}) }
```
[[Medium]] [[Run]]