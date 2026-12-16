```
// exit: выход из вызова — ячейки фрейма как до вызова
func (in *Interp) exit(k *kont) {
ps := k.fr.ps()
in.stop = k.vacant
if k.local {ps.cells = append(ps.cells[:0], in.stack[k.mark:k.mark+k.cnt]...); in.stack = in.stack[:k.mark]; k.fr.depth--; return}
for i, key := range k.keep {ps.cells[ps.idx[key]] = k.olds[i]} }
```
[[Interp]] [[Kont]] [[Ps]]