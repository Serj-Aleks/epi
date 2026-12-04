```
// slotAt: узел записи i — слот предикации записи-блока под ней: левый (ph 2) или правый (ph 9)
func (in *Interp) slotAt(i int) (nodus, error) {
if i == 0 || in.ks[i-1].op != opBlock {return nil, fmt.Errorf("снимок: под записью %d нет блока", i)}
p := &in.ks[i-1]
if p.i >= len(p.bn.preds) {return nil, fmt.Errorf("снимок: запись %d — нет предикации %d", i, p.i)}
pn := &p.bn.preds[p.i]
switch {
case p.ph == 2: return pn.left, nil
case p.ph == 9 && pn.right != nil: return pn.right, nil}
return nil, fmt.Errorf("снимок: запись %d — блок под ней не вычисляет слот", i) }
```
[[Interp]] [[Nodus]] [[OpBlock]]