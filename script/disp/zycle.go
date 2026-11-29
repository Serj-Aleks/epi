// epi/script/disp/zycle.go
// zycle: интерпретатор цикла второго уровня — препозиция recur
package disp
import ("strconv"; "epi/script/format")
// recurOf: узел recur { In : … As : Фрейм.Параметр Corpus : [ … ] }; запись не по форме — не распознано
func (in *Interp) recurOf(s *slot) nodus {
if s.prefix == nil || s.op != nil || len(s.a) != 1 || s.a[0].Kind != format.Object {return &failNode{a: s.toks(), why: "— recur интерпретирует только «recur { In : … As : … Corpus : [ … ] }»"}}
var src, as, corpus []format.Value
for _, e := range s.a[0].Entries() {
	switch format.Key(e.Key.Text) {
	case "In": src = e.Value
	case "As": as = e.Value
	case "Corpus": corpus = e.Value}}
if src == nil || len(as) != 1 || as[0].Kind != format.Field || len(corpus) != 1 || corpus[0].Kind != format.Array {return &failNode{a: s.toks(), why: "— recur — нужны In, As (Фрейм.Параметр) и Corpus ([ … ])"}}
n := &recurNode{s: s, src: in.operandOf(src, false), as: defNode{s: &slot{def: &as[0]}}, body: in.blockOf(corpus[0].Items)}
if f, p, ok := splitField(as[0].Text); ok {n.as.field, n.as.frame, n.as.param, n.as.fk, n.as.pk = true, f, p, format.Key(f), format.Key(p)}; return n }
// run: цикл — элементы In по очереди в As, Corpus на каждом шаге; In — блок, число N (1…N) или имя, дающее то или другое; ответ — последнего шага
func (n *recurNode) run(in *Interp, env *Env) (format.Value, error) {
items, err := n.src.run(in, env)
if err != nil {return none, err}
count := -1
if f, integer, isNum := num(&items); isNum {
	if !integer || f < 0 || f > float64(in.Limit) {in.unknown(n.s.toks(), "— recur — In-число: целое от 0 до лимита шагов"); return none, nil}
	count = int(f)} else if items.Kind != format.Array {in.unknown(n.s.toks(), "— recur — In должен быть блоком [ … ], числом или их именем"); return none, nil}
r := none
for i := 0; ; i++ {
	var it format.Value
	if count >= 0 {
		if i >= count {break}
		it = format.Value{Kind: format.Integer, Text: strconv.Itoa(i + 1)}} else {
		if i >= len(items.Items) {break}
		it = items.Items[i]}
	if it.Kind == format.Expr {if it, _, err = in.block(it.Items, env); err != nil {return none, err}}
	if err := in.store(&n.as, it, nil, env); err != nil {return none, err}
	if err := in.step(); err != nil {return none, err}
	if r, _, err = in.runBlock(n.body, env); err != nil {return none, err}}
if n.zn != len(in.Frames) {n.zf, n.zn = in.FrameOf("zycle"), len(in.Frames)}
in.use(n.zf); return r, nil }
