```
// kMistk: текст вычислен — ошибка; не строка — не распознано
func (in *Interp) kMistk(acc *format.Value) error {
k := &in.ks[len(in.ks)-1]
if k.ph == 0 {k.ph = 1; if p, err := in.nodEval(k.pn.a, k.env, acc); err != nil || p {return err}}
s := k.pn.s
in.pop()
t, ok := text(acc)
*acc = none
if !ok {in.unknown(s.toks(), "— mistk: текст ошибки — строка"); return nil}
if _, fr := in.prepOf("mistk"); fr != nil {in.use(fr)}; return errors.New(t) }
```
[[Interp]] [[NodEval]] [[None]] [[Pop]] [[PrepOf]] [[Text]] [[Toks]] [[Unknown]] [[Use]] [[Value]]
