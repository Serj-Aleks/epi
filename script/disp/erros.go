// epi/script/disp/erros.go
// erros: интерпретатор ошибок — mistk T: поднять ошибку с текстом T (вычисление прекращается вверх по вызовам, как return err в Go);
// fixer [ предикация ]: выполнить с перехватом — пара [ значение @none ] или [ @none "текст ошибки" ]; нераспознанное внутри — тоже ошибка, без вопроса
package disp
import ("errors"; "epi/script/format")
// errosFrame: фрейм erros; ядро — в mistk и fixer (нужен контекст)
func errosFrame() *Frame {
stub := func(a, b *format.Value) (format.Value, bool) {return none, false}
return &Frame{Name: "erros", Kernel: map[string]Prep{"mistk": stub, "fixer": stub}} }
// raise: «mistk T» — запись opMistk: T вычисляется, затем ошибка с текстом T (строка)
func (in *Interp) raise(n *prepNode, env *Env, out *format.Value) (bool, error) {
if s := n.s; s.prefix == nil || s.op != nil {in.unknown(s.toks(), "— mistk пишется в начале: mistk \"что не так и что делать\""); *out = none; return false, nil}
in.push(opMistk, env).pn = n; return true, nil }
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
// fixer: «fixer [ предикация ]» — запись opFixer над блоком: пара [ значение @none ]; ошибка внутри — [ @none "текст" ] (loop), нераспознанное внутри — тоже ошибка (caveo);
// ошибка Stopped (лимит) не перехватывается
func (in *Interp) fixer(n *prepNode, env *Env, out *format.Value) (bool, error) {
s := n.s
if s.prefix == nil || s.op != nil || len(s.a) != 1 || s.a[0].Kind != format.Array {in.unknown(s.toks(), "— fixer пишется в начале с блоком: fixer [ предикация ]"); *out = none; return false, nil}
if _, fr := in.prepOf("fixer"); fr != nil {in.use(fr)}
in.caveo++
in.push(opFixer, env).ph = 1
_, err := in.evalVals(s.a[0].Items, env, out); return true, err }
// kFixer: блок выполнен без ошибки — пара [ значение @none ]
func (in *Interp) kFixer(acc *format.Value) error {
in.caveo--
in.pop()
*acc = format.Value{Kind: format.Array, Items: []format.Value{*acc, none}}; return nil }
