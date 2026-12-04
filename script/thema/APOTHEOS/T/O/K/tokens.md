```
// tokens: слова имени для нечёткого поиска — системный фрейм Verb (строчными, разделители — пробел, «-», «_»); Verb не ответил — слов нет (в журнал)
func (q *Medium) tokens(s string) format.Value {
v, err := q.core.Invoke("Verb", []format.Value{{Kind: format.String, Text: s}}, q.cenv)
if err != nil || v.Kind != format.Array {log.Printf("Verb %q: %v", s, err); return format.Value{Kind: format.Array}}; return v }
```
[[Invoke]] [[Kind]] [[Medium]] [[Value]]
