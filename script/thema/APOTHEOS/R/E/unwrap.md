```
// unwrap: слот из одной группы ( … ) — её содержимое: скобки только группируют слот
func unwrap(vs []format.Value) []format.Value {
if len(vs) == 1 && vs[0].Kind == format.Expr {return vs[0].Items}; return vs }
```
[[Kind]] [[Value]]