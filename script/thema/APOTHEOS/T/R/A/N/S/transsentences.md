```
// transSentences: предложения текста — те же концы, что у transTokens — системный фрейм Frasis
func (q *Medium) transSentences(text string) []string {return q.texts("Frasis", text) }
```
[[Medium]] [[Texts]]