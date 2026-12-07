```
// prepOf: первый интерпретатор символа препозиции и его фрейм (цепочка — prepAll)
func (in *Interp) prepOf(sym string) (Prep, *Frame) {
if c := in.prepAll(sym); len(c) > 0 {return c[0].p, c[0].f}; return nil, nil }
```
[[Frame]] [[Interp]] [[Prep]] [[PrepAll]]
