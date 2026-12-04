```
// recurNode: recur { In : … As : Фрейм.Параметр Corpus : [ … ] }; zf — фрейм zycle (для Used) при числе фреймов zn
type recurNode struct {
	s    *slot
	src  nodus
	as   defNode
	body *blockNode
	zn   int
	zf   *Frame}
```
[[BlockNode]] [[DefNode]] [[Frame]] [[Nodus]] [[Slot]]