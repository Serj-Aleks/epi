```
// resolve: препозиция-токен — символ (sym) или фрейм-интерпретатор (frame); алиасы раскрываются, неопределённый терм — ядра (sin, ln); алиас на объект-фрейм — этот фрейм
func resolve(v format.Value, env *Env) (sym string, frame *binding) {
for depth := 0; depth < 16; depth++ {
	if v.Kind == format.Op {return v.Text, nil}
	b, _ := env.find(v.Text)
	if b == nil && v.Kind == format.Term {return v.Text, nil}
	if b == nil || len(b.pred) != 1 {return "", nil}
	switch w := b.pred[0]; {
	case w.Kind == format.Array: return "", b
	case isPrepTok(w):
		v = w
	case w.Kind == format.Term:
		if fb, _ := env.findFrame(w.Text); fb != nil && len(fb.pred) == 1 && fb.pred[0].Kind == format.Array {return "", fb}; return "", nil
	default: return "", nil}}; return "", nil }
```
[[Binding]] [[Env]] [[Find]] [[Findframe]] [[Ispreptok]] [[Kind]] [[Value]]