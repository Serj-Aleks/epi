```
// closeOthers: закрыть для записи все открытые сеансы темы, кроме name — история темы одна, без ветвлений
func (q *Medium) closeOthers(name string) error {
es, err := arca.Catalog(filepath.Join(q.themaDir(), "prtcl"))
if err != nil {return nil}
for _, e := range es {
	n := e.Name()
	if n == name || !strings.HasPrefix(n, "seans-") || !strings.HasSuffix(n, ".epi") {continue}
	if st, err := arca.Info(q.seans(n)); err == nil && st.Mode().Perm()&0200 != 0 {if err := arca.Lock(q.seans(n)); err != nil {return err}}}
return nil }
```
[[Catalog]] [[Info]] [[Lock]] [[Medium]] [[Seans]] [[ThemaDir]]
