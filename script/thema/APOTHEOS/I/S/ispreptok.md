```
// isPrepTok: токен — препозиция: символ (кроме ->, :, .) или терм со строчной
func isPrepTok(v format.Value) bool {
switch v.Kind {
case format.Op: return v.Text != "->" && v.Text != ":" && v.Text != "."
case format.Term: return format.IsPrepTerm(v.Text)}; return false }
```
[[Isprepterm]] [[Kind]] [[Value]]