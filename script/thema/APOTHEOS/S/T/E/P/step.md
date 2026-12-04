```
// step: шаг интерпретации; лимит исчерпан — вопрос, продолжать ли (отложен до границы записи — askAt; нет Ask — остановка сразу)
func (in *Interp) step() error {
in.steps++
if in.Limit > 0 && in.steps > in.allowed {
	if in.Ask == nil {return Stopped{in.steps - 1}}
	in.allowed += in.Limit
	in.pends = append(in.pends, pend{Q: fmt.Sprintf("исчерпан лимит %d шагов. Продолжать?", in.Limit), Limit: true, N: in.steps - 1, lvl: in.nest})}; return nil }
```
[[Interp]] [[Pend]] [[Stopped]]