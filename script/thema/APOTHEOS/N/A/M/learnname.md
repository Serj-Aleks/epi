```
// learnName: слово w — концепт name в папке root: совпало с именем — новый концепт, иначе синоним (Alias)
func (q *Medium) learnName(root, w, name string, idx map[string]string) bool {
if q.checkName(name) != nil {return false}
path := q.letterPath(root, name)
if strings.EqualFold(name, w) {
	if !arca.Exists(path) {if err := arca.WriteLines(path, nil); err != nil {return false}}
	idx[w] = name; return true}
var al []format.Value
for k, n := range idx {if n == name && !strings.EqualFold(k, name) {al = append(al, format.Value{Kind: format.Term, Text: k})}}
al = append(al, format.Value{Kind: format.Term, Text: w})
if err := q.writeParam(path, "Alias", []format.Value{{Kind: format.Array, Items: al}}); err != nil {return false}
idx[w], idx[strings.ToLower(name)] = name, name; return true }
```
[[CheckName]] [[Exists]] [[Kind]] [[LetterPath]] [[Medium]] [[Value]] [[WriteLines]] [[WriteParam]]
