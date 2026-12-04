```
// qtext: текст спутника без разметки
func qtext(s string) string {return strings.TrimSpace(reSpace.ReplaceAllString(reMarks.ReplaceAllString(reTags.ReplaceAllString(s, " "), " "), " ")) }
```
[[ReMarks]] [[ReSpace]] [[ReTags]]
