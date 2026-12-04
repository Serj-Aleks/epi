```
// aLess: a раньше b в литеральном порядке темы — по ключам Lord
func (q *Medium) aLess(a, b string) bool {return slices.Compare(q.litKey(a), q.litKey(b)) < 0 }
```
[[LitKey]] [[Medium]]
