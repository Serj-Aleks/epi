```
// gidRename: имя old → name в реестре Gid темы theme (rename)
func (q *Medium) gidRename(theme, old, name string) error {
b, err := arca.Read(q.gidFile(theme))
if err != nil {return nil}
var ls []string
for _, l := range strings.Split(strings.TrimRight(string(b), "\n"), "\n") {
	if vs, err := format.Parse(l); err == nil && isEpiParam(vs) && format.SameTerm(vs[0].Text, old) {l = name + " : " + format.Canon(vs[2:])}
	ls = append(ls, l)}
return arca.WriteLines(q.gidFile(theme), ls) }
```
[[Canon]] [[GidFile]] [[IsEpiParam]] [[Medium]] [[Parse]] [[Read]] [[SameTerm]] [[WriteLines]]
