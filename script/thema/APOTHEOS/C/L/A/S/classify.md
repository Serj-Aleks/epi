```
// classify: класс слова по словарям; для объекта — имя концепта, для числительного — число
func (q *Medium) classify(w string, d dicts) (string, string) {
if w == "—" {return "defnt", ""}
if r, _ := utf8.DecodeRuneInString(w); unicode.IsDigit(r) {return "number", ""}
for _, c := range []string{"xdict", "defnt", "preposit"} {if arca.Exists(q.dictFile(c, w)) {return c, ""}}
for _, f := range q.in.Frames {if _, ok := f.Kernel[w]; ok {return "preposit", ""}}
if v, ok := epiParam(q.dictFile("numer", w), w); ok {return "numer", format.Canon(v)}
if n, ok := d.obj[w]; ok {return "thema", n}; return "", "" }
```
[[Canon]] [[DictFile]] [[Dicts]] [[EpiParam]] [[Exists]] [[Medium]]