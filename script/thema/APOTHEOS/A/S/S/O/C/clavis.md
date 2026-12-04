```
// clavis: ключ пары — терм, если текст читается как терм, иначе строка («"7" : …»)
func clavis(s string) format.Value {
if vs, err := format.Parse(s); err == nil && len(vs) == 1 && vs[0].Kind == format.Term {return vs[0]}; return format.Value{Kind: format.String, Text: s} }
```
[[Kind]] [[Parse]] [[Value]]
