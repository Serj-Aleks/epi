```
// state: темы, сеансы, диалог, ожидающий вопрос (страницу можно перезагрузить, не потеряв его) и типы спутников
func (q *Medium) state() map[string]any {
ss, err := q.list()
if err != nil {log.Print(err)}
ts, err := q.themes()
if err != nil {log.Print(err)}; return map[string]any{
	"themes": ts, "theme": q.theme, "satTypes": satTypes,
	"seanses": ss, "current": q.cur, "closed": q.closed, "turns": q.turns,
	"pending": map[string]any{"pred": q.pPred, "question": q.pQuest, "options": q.pOpts}, "dies": q.diesNow(),} }
```
[[DiesNow]] [[List]] [[Medium]] [[Sattypes]] [[Themes]]
