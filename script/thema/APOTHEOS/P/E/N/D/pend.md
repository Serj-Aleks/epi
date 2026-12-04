```
// pend: отложенный вопрос — Q текст; «записать?» — предикация Text; лимит — Limit, остановка после N шагов; lvl — уровень машины
type pend struct {
	Q, Text string
	Limit   bool
	N       int
	lvl     int}
```