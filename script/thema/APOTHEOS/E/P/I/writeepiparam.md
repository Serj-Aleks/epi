```
// writeEpiParam: «Ключ : значение» в потоке предикаций path — заменяет строку параметра key или дописывается
func writeEpiParam(path, key string, v []format.Value) error {
line, found := key+" : "+format.Canon(v), false
var ls []string
if b, err := arca.Read(path); err == nil {
	for _, l := range strings.Split(string(b), "\n") {
		if strings.TrimSpace(l) == "" {continue}
		if vs, err := format.Parse(l); err == nil && isEpiParam(vs) && format.SameTerm(vs[0].Text, key) {if found {continue}; l, found = line, true}
		ls = append(ls, l)}}
if !found {ls = append(ls, line)}; return arca.WriteLines(path, ls) }
```
[[Canon]] [[IsEpiParam]] [[Parse]] [[Read]] [[SameTerm]] [[Value]] [[WriteLines]]
