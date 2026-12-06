```
// swapBodies: имя old → name в телах и параметрах активных фреймов темы (вызовы, полные имена)
func (q *Medium) swapBodies(old, name string) error {
return arca.Walk(q.themaDir(), func(path string, d os.DirEntry, err error) error {
	if err != nil {return nil}
	if d.IsDir() && d.Name() == "prtcl" {return filepath.SkipDir}
	if d.IsDir() || !strings.HasSuffix(path, ".uic") {return nil}; return q.swapBody(path, old, name)}) }
```
[[Medium]] [[SwapBody]] [[ThemaDir]] [[Walk]]
