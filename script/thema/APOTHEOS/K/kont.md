```
// kont: запись стека выполнения (machn.go) — узел, его контекст и место (ph), где продолжить; значение ребёнка приходит в acc записи-родителя;
// res, va, i, cnt — состояние записи; вызов фрейма: name, fr, ячейки на время вызова (local, mark, cnt) или прежние связи (keep, olds), контекст тела inst, связи аргументов bs, аргументы es;
// aux — состояние order и vecsl
type kont struct {
	op, ph uint8
	local  bool
	vacant    bool // вызов: тело исчерпано без перехода — отказ для цепочки (zept)
	i, cnt int
	mark   int
	env    *Env
	inst   *Env
	bn     *blockNode
	pn     *prepNode
	dn     *defNode
	rn     *recurNode
	fr     *binding
	name   string
	keep   []string
	olds   []*binding
	bs     []binding
	es     []format.Entry
	aux    any
	res    format.Value
	va     format.Value}
```
[[Binding]] [[BlockNode]] [[DefNode]] [[Entry]] [[Env]] [[PrepNode]] [[RecurNode]] [[Value]]