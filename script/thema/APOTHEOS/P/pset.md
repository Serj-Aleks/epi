```
// pset: параметры фрейма в нумерованных ячейках; номер имени (idx) даётся при первой записи и не меняется; роли In (roles, их ключи rkeys) прочитаны по связи In (inB); bad — в In не имя роли
type pset struct {
	idx   map[string]int
	cells []*binding
	inB   *binding
	roles []string
	rkeys []string
	bad   bool}
```
[[Binding]]