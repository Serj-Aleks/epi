```
// isPrep: токен i — препозиция
func (r reader) isPrep(i int) bool { return i < len(r.vs) && isPrepTok(r.vs[i]) }
```
[[Ispreptok]] [[Reader]]