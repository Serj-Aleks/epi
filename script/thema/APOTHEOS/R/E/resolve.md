```
// resolve: препозиция-токен — символ (sym) или фрейм-интерпретатор (frame); определения раскрываются, неопределённый терм — ядра (sin, ln); определение через объект-фрейм — этот фрейм;
// цепочка «п : [ … ]» — её связь (frame) и zep
func resolve(v format.Value, env *Env) (sym string, frame *binding, zep bool) {
for depth := 0; depth < 16; depth++ {
	if v.Kind == format.Op {return v.Text, nil, false}
	b, _ := env.find(v.Text)
	if b == nil && v.Kind == format.Term {return v.Text, nil, false}
	if b == nil || len(b.pred) != 1 {return "", nil, false}
	switch w := b.pred[0]; {
	case w.Kind == format.Array: return "", b, true
	case isPrepTok(w):
		v = w
	case w.Kind == format.Term:
		if fb, _ := env.findFrame(w.Text); fb != nil && len(fb.pred) == 1 && fb.pred[0].Kind == format.Array {return "", fb, false}; return "", nil, false
	default: return "", nil, false}}; return "", nil, false }
```
[[Binding]] [[Env]] [[Find]] [[Findframe]] [[Ispreptok]] [[Kind]] [[Value]]