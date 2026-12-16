```
// forma: предикация seg с препозицией, у которой нет интерпретатора, — правила фрейма, объявившего её в Forma : [ … ];
// результат (cur) выполняется (opBlock); ok — правило подошло; препозицию объявили два фрейма — ошибка (фреймы контекста смотрятся по алфавиту)
func (in *Interp) forma(seg []format.Value, env *Env) ([]format.Value, bool, error) {
for _, t := range seg {
	if t.Kind != format.Term || !format.IsPrepTerm(t.Text) || in.Raw[t.Text] != nil {continue}
	if _, f := in.prepOf(t.Text); f != nil {continue}
	if sym, fr, _ := resolve(t, env); fr != nil || sym != t.Text {continue}
	if b, _ := env.find(t.Text); b != nil {continue}
	var name string
	var fb *binding
	for e := env; e != nil; e = e.parent {
		for _, k := range e.sorted() {
			b, _ := e.own(k)
			pb := b.params.held("Forma")
			if pb == nil || len(pb.pred) != 1 || pb.pred[0].Kind != format.Array || len(b.pred) != 1 || b.pred[0].Kind != format.Array {continue}
			for _, p := range pb.pred[0].Items {
				if p.Text != t.Text {continue}
				if fb != nil && fb != b {return nil, false, fmt.Errorf("препозицию «%s» объявили в Forma два фрейма: %s и %s", t.Text, name, k)}
				name, fb = k, b}}}
	if fb == nil {continue}
	cur, done, err := in.rewrite(name, fb, seg)
	if err != nil || !done {return nil, false, err}
	in.use(&Frame{Name: name}); return cur, true, nil}
return nil, false, nil }
```
[[Binding]] [[Env]] [[Find]] [[Frame]] [[Held]] [[Interp]] [[IsPrepTerm]] [[Kind]] [[Own]] [[PrepOf]] [[Resolve]] [[Rewrite]] [[Sorted]] [[Use]] [[Value]]
