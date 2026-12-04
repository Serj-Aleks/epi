```
// prepNode: препозиция в начале или между операндами; запомнено: символ (sym; fixed — символ-оператор, искать не нужно), интерпретатор (kf) и его фрейм (kfr)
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
	kf    Prep
	kfr   *Frame
	spec  func(*Interp, *prepNode, *Env, *format.Value) (bool, error)
	raw   bool}
```
[[Env]] [[Frame]] [[Interp]] [[Look]] [[Nodus]] [[Prep]] [[Slot]] [[Value]]