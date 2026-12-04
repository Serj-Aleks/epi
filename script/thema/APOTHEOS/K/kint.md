```
// kint, kflag, ktext: целое (нет — 0), флаг (нет — @false), текст строки ключа
func kint(vs []format.Value) int {
if len(vs) != 1 {return 0}
n, _ := strconv.Atoi(vs[0].Text); return n }
```
[[Value]]