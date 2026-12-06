```
// epiParam: значение параметра key в потоке предикаций path («Ключ : значение»); нет — false
func epiParam(path, key string) ([]format.Value, bool) {
b, err := arca.Read(path)
if err != nil {return nil, false}
for _, vs := range disp.EpiLines(b) {if isEpiParam(vs) && format.SameTerm(vs[0].Text, key) {return vs[2:], true}}; return nil, false }
```
[[EpiLines]] [[IsEpiParam]] [[Read]] [[SameTerm]] [[Value]]
