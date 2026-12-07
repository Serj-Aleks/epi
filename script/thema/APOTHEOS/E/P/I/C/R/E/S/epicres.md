```
// EpicRes: сверка темы с кодом — расхождения строками, собранные файлы (путь → текст) и части, файлы, отличные от script, и тема — весь код (собралась без ошибок, концепт у каждого файла)
type EpicRes struct {Out []string; Files map[string]string; Segs map[string][]epicSeg; Changed []string; Whole bool}
```
[[EpicSeg]]
