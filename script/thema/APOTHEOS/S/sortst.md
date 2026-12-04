```
// sortSt: состояние order — слияние снизу вверх: a — текущий порядок, b — следующий; отрезки длины width, сливаются [lo,mid) и [mid,hi): i, j — откуда, o — куда; on — слияние идёт
type sortSt struct {
	name           string
	fb             *binding
	a, b           []format.Value
	width, lo, mid int
	hi, i, j, o    int
	on             bool}
```
[[Binding]] [[Value]]