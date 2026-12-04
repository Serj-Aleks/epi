```
// ptok: токен препозиции слота
func (n *prepNode) ptok() *format.Value {
if n.s.prefix != nil {return n.s.prefix}; return n.s.op }
```
[[PrepNode]] [[Value]]
