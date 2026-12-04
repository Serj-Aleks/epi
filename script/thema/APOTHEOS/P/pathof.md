```
// pathOf: файл концепта — системного фрейма (sys: только sdict) или по conceptPath (тема, лексикон корней, sdict)
func (q *Medium) pathOf(name string, sys bool) string {
if sys {return q.sdictFile(name)}; return q.conceptPath(name) }
```
[[ConceptPath]] [[Medium]] [[SdictFile]]
