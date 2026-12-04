```
// pop: запись выполнена; не обнуляется (поля пишет push и сама запись)
func (in *Interp) pop() { in.ks = in.ks[:len(in.ks)-1] }
```
[[Interp]]