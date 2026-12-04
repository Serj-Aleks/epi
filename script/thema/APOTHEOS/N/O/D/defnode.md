```
// defNode: определение; field — «Фрейм.Параметр : значение», now: ( … ) вычисляется сейчас, иначе связывается без вычисления; номер ячейки i запомнен для ps
type defNode struct {
	s            *slot
	field        bool
	frame, param string
	fk, pk       string
	now          *blockNode
	l            look
	ps           *pset
	i            int}
```
[[BlockNode]] [[Look]] [[Pset]] [[Slot]]
