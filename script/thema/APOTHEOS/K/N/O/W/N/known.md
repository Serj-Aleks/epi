```
// known: файл концепта темы в указатель (новый концепт виден сразу; кто ссылался на него раньше — уже в обратных, invIndex), файлы лексикона — нет
func (q *Medium) known(path string) {
if q.theme == "" || !strings.HasPrefix(path, q.themaDir()+string(filepath.Separator)) {return}
q.cidx[strings.ToLower(strings.TrimSuffix(filepath.Base(path), ".uic"))] = path
if setting(path, gidName) == "" {if err := q.gidNew(path); err != nil {log.Print(err)}} }
```
[[GidName]] [[GidNew]] [[Medium]] [[Setting]] [[ThemaDir]]
