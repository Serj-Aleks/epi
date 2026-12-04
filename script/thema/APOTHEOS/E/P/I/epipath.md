```
// epiPath: файл потока предикаций по буквам имени — <корень>/<буквы>/<имя>.epi (словари лексикона)
func (q *Medium) epiPath(root, name string) string {
p := q.letterPath(root, name)
if p == "" {return ""}; return strings.TrimSuffix(p, ".uic") + ".epi" }
```
[[LetterPath]] [[Medium]]