```
// IsPrepTerm: терм — препозиция (со строчной буквы)
func IsPrepTerm(s string) bool {
for _, r := range s {return unicode.IsLower(r)}; return false }
```