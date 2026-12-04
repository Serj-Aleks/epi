```
// paramNode: «Фрейм.Параметр» — значение параметра; номер ячейки i запомнен для набора параметров ps; узлы живой формулы (lb) — по началу (lp) и длине (ln) её предикации
type paramNode struct {
	a      []format.Value
	frame, param string
	fk, pk string
	l      look
	ps     *pset
	i      int
	lp     *format.Value
	ln     int
	lb     *blockNode}
```
[[BlockNode]] [[Look]] [[Pset]] [[Value]]
