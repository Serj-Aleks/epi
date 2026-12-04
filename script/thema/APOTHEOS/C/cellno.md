```
// cellNo: номер ячейки параметра; новое имя — новый номер
func (p *pset) cellNo(k string) int {
i, ok := p.idx[k]
if !ok {i = len(p.idx); p.idx[k] = i}; return i }
```
[[Pset]]
