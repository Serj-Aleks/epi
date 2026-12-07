```
// gidPut: Gid g — моделью в конец файла концепта path (следующий свободный индекс); остальные модели и их запись не меняются; clone — прежний Gid меняется на месте (writeParam);
// концепт темы — строкой «Имя : Gid» в реестр темы prtcl/gid.epi (апдейт его не трогает)
func (q *Medium) gidPut(path, g string) error {
ms, _, err := readModelsAt(path)
if err != nil {return err}
if t := q.themeOf(path); t != "" {if err := writeEpiParam(q.gidFile(t), disp.ConceptName(path, ""), []format.Value{{Kind: format.String, Text: g}}); err != nil {return err}}
for _, m := range ms {if format.SameTerm(m.L, gidName) {return q.writeParam(path, gidName, []format.Value{{Kind: format.String, Text: g}})}}
nm := []disp.Model{{L: gidName, R: strconv.Quote(g)}}
all := append(ms, nm...)
if err := q.indexModels(all); err != nil {return err}
b, _ := arca.Read(path)
if len(b) > 0 && b[len(b)-1] != '\n' {b = append(b, '\n')}
m := all[len(all)-1]
return arca.Write(path, append(b, "l-"+m.G+" "+m.L+"\nr-"+m.G+" "+m.R+"\n"...)) }
```
[[ConceptName]] [[GidFile]] [[GidName]] [[IndexModels]] [[Kind]] [[Medium]] [[Model]] [[Read]] [[ReadModelsAt]] [[SameTerm]] [[ThemeOf]] [[Value]] [[Write]] [[WriteEpiParam]] [[WriteParam]]
