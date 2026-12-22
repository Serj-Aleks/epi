```
// defBind: имя s.def связывается с toks; определение, ведущее к самому себе (цикл), — ошибка; параметры фрейма при новом теле сохраняются
func (in *Interp) defBind(s *slot, toks []format.Value, env *Env) error {
if s.prepDef && toks[0].Kind != format.Array {
	chain, t := []string{s.def.Text}, toks[0]
	for depth := 0; depth < 64; depth++ {
		chain = append(chain, t.Text)
		if t.Text == s.def.Text || (!format.IsPrepTerm(t.Text) && format.SameTerm(t.Text, s.def.Text)) {return fmt.Errorf("цикл определений: %s — определение препозиции не может вести к самому себе", strings.Join(chain, " → "))}
		b, _ := env.find(t.Text)
		if b == nil || len(b.pred) != 1 || (b.pred[0].Kind != format.Term && b.pred[0].Kind != format.Op) {break}
		t = b.pred[0]}}
nb := &binding{pred: toks, env: env}
if old, _ := env.find(s.def.Text); old != nil && !format.IsPrepTerm(s.def.Text) {nb.params = old.params}
env.set(s.def.Text, nb)
if in.OnFrame != nil && !format.IsPrepTerm(s.def.Text) && len(toks) == 1 && toks[0].Kind == format.Array {in.OnFrame(s.def.Text, toks[0].Items)}
if s.prepDef && in.OnPrepDef != nil {in.OnPrepDef(s.def.Text, format.Canon(toks))}; return nil }
```
[[Binding]] [[Canon]] [[Env]] [[Find]] [[Interp]] [[IsPrepTerm]] [[Kind]] [[SameTerm]] [[Set]] [[Slot]] [[Value]]
