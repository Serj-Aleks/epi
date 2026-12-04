```
// rewrite: правила тела фрейма name к значениям vs — первое совпавшее; у фрейма с Iterum : @true — снова до нормальной формы; done — хоть одно подошло
func (in *Interp) rewrite(name string, b *binding, vs []format.Value) ([]format.Value, bool, error) {
vars := map[string]bool{}
for _, r := range roleNames(b, "In") {vars[format.Key(r)] = false}
for _, r := range roleNames(b, "Conseq") {vars[format.Key(r)] = true}
role := func(v format.Value) (string, bool, bool) {
	if v.Kind != format.Field {return "", false, false}
	f, r, ok := strings.Cut(v.Text, ".")
	if !ok || !format.SameTerm(f, name) {return "", false, false}
	seq, ok := vars[format.Key(r)]; return format.Key(r), seq, ok}
once := func(vs []format.Value) ([]format.Value, bool, error) {
	for _, seg := range segments(b.pred[0].Items) {
		if err := in.step(); err != nil {return nil, false, err}
		i := 0
		for i < len(seg) && !isModel(seg[i]) {i++}
		if i == len(seg) {continue}
		bind := map[string][]format.Value{}
		if match(unwrap(seg[:i]), unwrap(vs), bind, role) {return subst(unwrap(seg[i+1:]), bind, role), true, nil}}; return vs, false, nil}
pb := b.params.held("Iterum")
again := pb != nil && len(pb.pred) == 1 && pb.pred[0].Kind == format.Literal && pb.pred[0].Text == "@true"
cur, done, err := once(vs)
if err != nil || !done {return cur, done, err}
for more := true; more && again; {if cur, more, err = once(cur); err != nil {return nil, false, err}}; return cur, true, nil }
```
[[Binding]] [[Held]] [[Interp]] [[IsModel]] [[Key]] [[Kind]] [[Match]] [[RoleNames]] [[SameTerm]] [[Segments]] [[Step]] [[Subst]] [[Unwrap]] [[Value]]
