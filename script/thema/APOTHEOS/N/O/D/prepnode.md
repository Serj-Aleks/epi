```
// prepNode: препозиция в начале или между операндами; запомнено: символ (sym; fixed — символ-оператор, искать не нужно), цепочка интерпретаторов с фреймами (kc)
// для символа ksym при числе фреймов kn; spec — препозиция, разбирающая слот сама (rescr, reduc …); raw — операнд без вычисления (Raw); rec — узел recur
type prepNode struct {
	s     *slot
	a, b  nodus
	rec   nodus
	l     look
	key   string
	sym   string
	fixed bool
	kn    int
	ksym  string
	kc    []kernRef
	spec  func(*Interp, *prepNode, *Env, *format.Value) (bool, error)
	raw   bool
	cat   bool // препозиция — цепочка «п : [ … ]» (symb)
}
```
[[Env]] [[Interp]] [[KernRef]] [[Look]] [[Nodus]] [[Slot]] [[Value]]
