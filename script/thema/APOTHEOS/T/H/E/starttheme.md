```
// startTheme: при запуске — тема и сеанс из state.epi, иначе тема последнего открытого сеанса, иначе первая; тем нет — ни одной;
// тема не загрузилась — в терминал, дальше следующая; не загрузилась ни одна — сервер без темы
func (q *Medium) startTheme() error {
ts, err := q.themes()
if err != nil || len(ts) == 0 {return err}
if t, s, p := q.loadState(); t != "" {
	if cur, ok := q.themeExists(t); ok {
		if err := q.switchTheme(cur); err == nil {
			if s != "" && s != q.cur && arca.Exists(q.seans(s)) {if err := q.switchTo(s); err != nil {return err}}
			if s == q.cur && !q.resumePendens() && p != nil {q.interrupted(p[0], p[1]); q.saveState()}; return nil} else {log.Printf("тема %s не загрузилась: %v", cur, err); q.theme = ""}}}
best, last := ts[0], ""
for _, t := range ts {
	q.theme = t
	ss, err := q.list()
	if err != nil {return err}
	for _, s := range ss {if !s.Closed && s.Name > last {best, last = t, s.Name}}}
for i, t := range append([]string{best}, ts...) {
	if i > 0 && t == best {continue}
	if err = q.switchTheme(t); err == nil {return nil}
	log.Printf("тема %s не загрузилась: %v", t, err); q.theme = ""}; return nil }
```
[[Exists]] [[Interrupted]] [[List]] [[LoadState]] [[Medium]] [[ResumePendens]] [[SaveState]] [[Seans]] [[SwitchTheme]] [[SwitchTo]] [[ThemeExists]] [[Themes]]