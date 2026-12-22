```
type slot struct {
	def    *format.Value  // ключ определения «Ключ : …»
	prepDef bool           // «имя : препозиция» — определение препозиции
	prefix *format.Value  // препозиция в начале
	a      []format.Value // операнд: значение или «Терм { аргументы }»
	op     *format.Value
	b      []format.Value
	val    []format.Value // значение определения — токены после «Ключ :», собираются один раз (defOf)
	ok     bool}
```
[[Value]]