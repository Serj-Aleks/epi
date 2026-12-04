```
// caseHint: подсказка — неопределённый терм со строчной читается как препозиция, а имелся в виду, вероятно, объект
func caseHint(toks []format.Value, env *Env) string {
for _, t := range toks {if t.Kind == format.Term && format.IsPrepTerm(t.Text) {if b, _ := env.find(t.Text); b == nil {return fmt.Sprintf(" («%s» со строчной буквы — препозиция; объект пишется с прописной: «%s»)", t.Text, upperFirst(t.Text))}}}; return "" }
```
[[Env]] [[Find]] [[Isprepterm]] [[Kind]] [[Upperfirst]] [[Value]]