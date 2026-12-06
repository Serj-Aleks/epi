```
// closeOthers: закрыть для записи все открытые сеансы темы, кроме name — история темы одна, без ветвлений; перед закрытием — версии изменившихся концептов (versAll, сеанс — последний из закрываемых)
func (q *Medium) closeOthers(name string) error {
es, err := arca.Catalog(filepath.Join(q.themaDir(), "prtcl"))
if err != nil {return nil}
var open []string
for _, e := range es {
	n := e.Name()
	if n == name || !strings.HasPrefix(n, "seans-") || !strings.HasSuffix(n, ".epi") {continue}
	if st, err := arca.Info(q.seans(n)); err == nil && st.Mode().Perm()&0200 != 0 {open = append(open, n)}}
if len(open) == 0 {return nil}
sort.Strings(open)
q.versAll(open[len(open)-1])
for _, n := range open {if err := arca.Lock(q.seans(n)); err != nil {return err}}
return nil }
```
[[Catalog]] [[Info]] [[Lock]] [[Medium]] [[Seans]] [[ThemaDir]] [[VersAll]]
