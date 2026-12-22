```
// defCheck: определение не параметра — определение препозиции (plus : +, max : Maximum), цепочка (plus : [ Vector + ] — имена фреймов и препозиции), фрейм (Count : [ … ]) — читается; иначе — вопрос «записать?»
func (in *Interp) defCheck(s *slot, env *Env) bool {
toks := s.val
if s.prepDef && len(toks) == 1 && toks[0].Kind == format.Array && !listNorm(toks[0].Items) {in.unknown(s.toks(), fmt.Sprintf("— в цепочке «%s : [ … ]» — имена фреймов с прописной и препозиции: %s : [ Vector + ]", s.def.Text, s.def.Text)); return false}
if format.IsPrepTerm(s.def.Text) && !s.prepDef {in.unknown(s.toks(), fmt.Sprintf("— «%s» со строчной буквы — препозиция, её определяют через препозицию, фрейм или цепочку; объект пишется с прописной: «%s : …»", s.def.Text, upperFirst(s.def.Text))); return false}
if s.def.Kind == format.Field {in.unknown(s.toks(), "— параметр пишется «Фрейм.Параметр», оба с прописной буквы"); return false}
if !format.IsPrepTerm(s.def.Text) && !(len(toks) == 1 && toks[0].Kind == format.Array) {in.unknown(s.toks(), fmt.Sprintf("— «%s» с прописной буквы — фрейм; значение получает параметр фрейма: «%s.A : …»", s.def.Text, s.def.Text)); return false}
return true }
```
[[ListNorm]] [[Env]] [[Interp]] [[IsPrepTerm]] [[Kind]] [[Slot]] [[Toks]] [[Unknown]] [[UpperFirst]]
