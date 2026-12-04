```
// rootInv: концепты всех тем, у которых корень name в Radix (radixIndex)
func (q *Medium) rootInv(name string) []string {
if q.rinv == nil {q.radixIndex()}
return append([]string(nil), q.rinv[strings.ToLower(name)]...) }
```
[[Medium]] [[RadixIndex]]