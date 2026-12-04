```
// rescr: правило тела «образец -> замена» по порядку, срабатывает первое совпавшее; место образца — роль фрейма «Фрейм.Роль»:
// роль In — одно значение, роль Conseq — последовательность (в том числе пустая), роль дважды — одно и то же;
// терм без пометки — буквально; результат — замена блоком [ … ]; не совпало — вопрос, у фрейма с Idem : @true — предикация как есть;
// Iterum : @true — переписывать снова до нормальной формы (ни одно правило не подошло), Agit : @true — выполнить результат в контексте вызова (opBlock);
// предикация из одной группы ( … ) — её содержимое
func (in *Interp) rescr(n *prepNode, env *Env, out *format.Value) (bool, error) {
s := n.s
*out = none
fail := func(why string) (bool, error) {in.unknown(s.toks(), "— rescr: "+strings.TrimPrefix(why, "— ")); return false, nil}
if s.prefix == nil || s.op != nil || len(s.a) != 2 || s.a[0].Kind != format.Term || s.a[1].Kind != format.Array {return fail("пишется «rescr Фрейм [ предикация ]»")}
name := s.a[0].Text
b, _ := env.findFrame(name)
if b == nil || len(b.pred) != 1 || b.pred[0].Kind != format.Array {return fail("— у «" + name + "» нет тела с правилами")}
flag := func(k string) bool {pb := b.params.held(format.Key(k)); return pb != nil && len(pb.pred) == 1 && pb.pred[0].Kind == format.Literal && pb.pred[0].Text == "@true"}
_, fr := in.prepOf("rescr")
cur, done, err := in.rewrite(name, b, s.a[1].Items)
if err != nil {return false, err}
if !done {
	if !flag("Idem") {return fail(fmt.Sprintf("— ни одно правило «%s» не подошло к %s", name, format.Canon([]format.Value{s.a[1]})))}
	cur = s.a[1].Items}
if fr != nil {in.use(fr)}
if flag("Agit") {return in.evalVals(cur, env, out)}
*out = format.Value{Kind: format.Array, Items: cur}; return false, nil }
```
[[Canon]] [[Env]] [[EvalVals]] [[FindFrame]] [[Held]] [[Interp]] [[Key]] [[Kind]] [[None]] [[PrepNode]] [[PrepOf]] [[Rewrite]] [[Toks]] [[Unknown]] [[Use]] [[Value]]
