```
// Value: узел дерева — у блоков Items, у остальных Text (написание, у строк — без кавычек)
type Value struct {
	Kind  Kind
	Text  string
	Items []Value
	Line  int
	Col   int
	End   int} // строка, на которой значение кончается
```
[[Kind]]