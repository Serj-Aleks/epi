```
// defCheck: определение не параметра — алиас препозиции (plus : +), фрейм (Count : [ … ]), препозиция-фрейм (dupla : [ … ]) — читается; иначе — вопрос «записать?»
func (in *Interp) defCheck(s *slot, env *Env) bool {
toks := s.val
if format.IsPrepTerm(s.def.Text) && !s.alias && !(len(toks) == 1 && toks[0].Kind == format.Array) {in.unknown(s.toks(), fmt.Sprintf("— «%s» со строчной буквы — препозиция, она определяется алиасом или фреймом; объект пишется с прописной: «%s : …»", s.def.Text, upperFirst(s.def.Text))); return false}
if s.def.Kind == format.Field {in.unknown(s.toks(), "— параметр пишется «Фрейм.Параметр», оба с прописной буквы"); return false}
if !format.IsPrepTerm(s.def.Text) && !(len(toks) == 1 && toks[0].Kind == format.Array) {in.unknown(s.toks(), fmt.Sprintf("— «%s» с прописной буквы — фрейм; значение получает параметр фрейма: «%s.A : …»", s.def.Text, s.def.Text)); return false}
return true }
```
[[Env]] [[Interp]] [[IsPrepTerm]] [[Kind]] [[Slot]] [[Toks]] [[Unknown]] [[UpperFirst]]
