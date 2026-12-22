```
// readSlot: слот с позиции i — определение (значение с препозиции — определение препозиции), препозиция в начале или между операндами
// у Raw-препозиции слово со строчной — операнд (qwest numer); в слоте одна препозиция; «Ключ :» в конце — пустое значение;
// «п : Фрейм» — определение препозиции на объект-фрейм; «п : [ Фрейм п … ]» — цепочка: несколько целей по порядку
func (r reader) readSlot(i int) (*slot, int) {
vs := r.vs
if format.IsDef(vs, i) {
	key := vs[i]
	if i+2 >= len(vs) {return &slot{def: &key, ok: true}, i + 2}
	if r.isPrep(i + 2) {return &slot{def: &key, a: vs[i+2 : i+3], prepDef: true, ok: true}, i + 3}
	if format.IsPrepTerm(key.Text) && i+3 == len(vs) && vs[i+2].Kind == format.Term && !format.IsPrepTerm(vs[i+2].Text) {return &slot{def: &key, a: vs[i+2 : i+3], prepDef: true, ok: true}, i + 3}
	if format.IsPrepTerm(key.Text) && i+3 == len(vs) && vs[i+2].Kind == format.Array {return &slot{def: &key, a: vs[i+2 : i+3], prepDef: true, ok: true}, i + 3}
	inner, j := r.readSlot(i + 2)
	inner.def = &key; return inner, j}
s := &slot{}
if r.isPrep(i) {
	p := vs[i]
	s.prefix = &p
	i++
	if p.Kind == format.Term && r.raw[p.Text] != nil && i+1 == len(vs) && vs[i].Kind == format.Term {s.a, s.ok = vs[i:i+1], true; return s, i + 1}}
a, j, ok := r.readOperand(i)
if !ok {return s, j}
s.a, i = a, j
if r.isPrep(i) {
	if s.prefix != nil {return s, i + 1}
	o := vs[i]
	s.op = &o
	b, j, ok := r.readOperand(i + 1)
	if !ok {return s, j}
	s.b, i = b, j
	if r.isPrep(i) {return s, i + 1}}
s.ok = true; return s, i }
```
[[Isdef]] [[Isprep]] [[Isprepterm]] [[Kind]] [[Reader]] [[Readoperand]] [[Slot]]