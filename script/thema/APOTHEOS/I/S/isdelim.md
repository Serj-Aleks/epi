```
func isDelim(r rune) bool { return isSpace(r) || strings.ContainsRune("[](){}", r) }
```
[[Isspace]]