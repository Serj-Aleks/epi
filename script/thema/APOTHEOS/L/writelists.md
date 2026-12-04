```
// writeLists: строка связи «Param : [ прямой ]»
func (q *Medium) writeLists(path, param string, d []string) error {return q.writeParam(path, param, []format.Value{listBlock(d)}) }
```
[[ListBlock]] [[Medium]] [[Value]] [[WriteParam]]