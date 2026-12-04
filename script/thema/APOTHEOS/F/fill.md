```
// fill: записать параметр в его ячейку
func (p *pset) fill(k string, b *binding) int {
i := p.cellNo(k)
for len(p.cells) <= i {p.cells = append(p.cells, nil)}
p.cells[i] = b; return i }
```
[[Binding]] [[CellNo]] [[Pset]]
