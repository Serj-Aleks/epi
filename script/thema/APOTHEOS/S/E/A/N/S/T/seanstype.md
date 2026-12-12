```
// seansType: тип предикации — по голове: определение (: на верхнем уровне), препозиция (первый терм со строчной или знак), имя (одно имя — открыть концепт, прочесть параметр),
// имя фрейма (первый терм с прописной, с аргументами), иначе значение
func seansType(p format.Value) string {
if p.Kind != format.Array {return "значение"}
for _, v := range p.Items {if v.Kind == format.Op && v.Text == ":" {return "определение"}}
for _, v := range p.Items {
	if v.Kind == format.Op {return v.Text}
	if v.Kind == format.Term {if r, _ := utf8.DecodeRuneInString(v.Text); unicode.IsLower(r) {return v.Text}}}
if len(p.Items) == 1 && (p.Items[0].Kind == format.Term || p.Items[0].Kind == format.Field) {return "имя"}
if len(p.Items) > 0 && (p.Items[0].Kind == format.Term || p.Items[0].Kind == format.Field) {return strings.SplitN(p.Items[0].Text, ".", 2)[0]}; return "значение" }
```
[[Kind]] [[Value]]
