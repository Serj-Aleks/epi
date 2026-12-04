```
// set: имя, связанное в иерархии контекстов, перевязывается там, новое — в текущем контексте; версия определений растёт (узлы ищут заново)
func (e *Env) set(name string, b *binding) {
k := format.Key(name)
defVer.Add(1)
if _, c := e.find(name); c != nil {c.place(k, b); return}
e.place(k, b) }
```
[[Binding]] [[DefVer]] [[Env]] [[Find]] [[Key]] [[Place]]
