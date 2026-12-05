```
// epicRes: сверка темы с кодом — расхождения строками, собранные файлы (путь → текст) и части, файлы, отличные от script, и тема — весь код (собралась без ошибок, концепт у каждого файла)
type epicRes struct {out []string; files map[string]string; segs map[string][]epicSeg; changed []string; whole bool}
```
[[EpicSeg]]
