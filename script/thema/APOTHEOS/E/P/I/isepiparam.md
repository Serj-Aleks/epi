```
// isEpiParam: предикация — «Ключ : значение»
func isEpiParam(vs []format.Value) bool { return len(vs) > 2 && vs[1].Kind == format.Op && vs[1].Text == ":" }
```
[[Kind]] [[Value]]