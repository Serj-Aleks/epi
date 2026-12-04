```
// Env: контекст — модели «имя -> предикация», имена сравниваются по format.Key; vars — nil, пока имён не больше четырёх
type Env struct {
	vars   map[string]*binding
	parent *Env
	// первые имена — прямо в контексте, без таблицы (контекст вызова фрейма — роли In)
	n      int
	ks     [4]string
	bs     [4]*binding}
```
[[Binding]]