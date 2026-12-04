```
// askAt: отложенные вопросы этого уровня — по порядку: «записать?» — да: в базу; лимит — нет: Stopped; на время вопроса снимок доступен (Snap), если уровень внешний
func (in *Interp) askAt(acc *format.Value) error {
i := len(in.pends)
for i > 0 && in.pends[i-1].lvl == in.nest {i--}
for i < len(in.pends) {
	p := in.pends[i]
	in.at, in.atI = acc, i
	yes := in.Ask != nil && in.Ask(p.Q)
	in.at = nil
	in.pends = append(in.pends[:i], in.pends[i+1:]...)
	if p.Limit && !yes {in.pends = in.pends[:i]; return Stopped{p.N}}
	if !p.Limit && yes {in.Unknown = append(in.Unknown, p.Text)}}; return nil }
```
[[Interp]] [[Stopped]] [[Value]]