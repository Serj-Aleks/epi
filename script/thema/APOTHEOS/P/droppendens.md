```
// dropPendens: снимка нет
func (q *Medium) dropPendens() {
if err := os.Remove(q.pendensPath()); err != nil && !os.IsNotExist(err) {log.Print(err)} }
```
[[Medium]] [[PendensPath]]