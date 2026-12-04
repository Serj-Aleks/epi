```
// fixer: «fixer [ предикация ]» — запись opFixer над блоком: пара [ значение @none ]; ошибка внутри — [ @none "текст" ] (loop), нераспознанное внутри — тоже ошибка (caveo);
// ошибка Stopped (лимит) не перехватывается
func (in *Interp) fixer(n *prepNode, env *Env, out *format.Value) (bool, error) {
s := n.s
if s.prefix == nil || s.op != nil || len(s.a) != 1 || s.a[0].Kind != format.Array {in.unknown(s.toks(), "— fixer пишется в начале с блоком: fixer [ предикация ]"); *out = none; return false, nil}
if _, fr := in.prepOf("fixer"); fr != nil {in.use(fr)}
in.caveo++
in.push(opFixer, env).ph = 1
_, err := in.evalVals(s.a[0].Items, env, out); return true, err }
```
[[Env]] [[EvalVals]] [[Interp]] [[Kind]] [[None]] [[OpBlock]] [[PrepNode]] [[PrepOf]] [[Push]] [[Toks]] [[Unknown]] [[Use]] [[Value]]
