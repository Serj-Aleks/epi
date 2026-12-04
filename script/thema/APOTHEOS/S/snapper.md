```
// snapper: обход графа снимка — номера контекстов, связей и наборов параметров по порядку обхода; gidx — гаусс-индексы моделей, модели объектов — с номеров eo, bo, po
type snapper struct {
	eo, bo, po int
	root  *Env
	envs  map[*Env]int
	binds map[*binding]int
	psets map[*pset]int
	el    []*Env
	bl    []*binding
	pl    []*pset
	gidx  []string}
```
[[Binding]] [[Env]] [[Pset]]