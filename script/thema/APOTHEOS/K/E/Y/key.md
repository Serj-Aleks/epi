```
// Key: ключ терма — первая буква как написана (строчная — препозиция, прописная — объект), остальные без учёта регистра
func Key(s string) string {
_, n := utf8.DecodeRuneInString(s)
rest := s[n:]
if l := strings.ToLower(rest); l != rest {return s[:n] + l}; return s }
```