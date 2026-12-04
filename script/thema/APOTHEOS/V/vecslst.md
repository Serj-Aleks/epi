```
// vecslSt: состояние vecsl с фреймом — строка, вхождения (ix), сколько групп подаётся (n), собранное (out) до last, очередное вхождение j
type vecslSt struct {
	str, name string
	fb        *binding
	ix        [][]int
	n, last   int
	j         int
	out       strings.Builder}
```
[[Binding]]