```
// paramValues: для ⊞ — системный фрейм Spectr: допустимые значения параметров (параметр → варианты) и Plura — параметры-списки
func (q *Medium) paramValues() map[string]any {
vals := map[string][]string{}
p := q.sdictFile("Spectr")
out := map[string]any{"values": vals, "plura": settingList(p, "Plura")}
b, err := arca.Read(p)
if err != nil {return out}
ls, _ := disp.ConceptLines(b)
for _, l := range ls {if k := disp.LineKey(l); disp.IsParam(l) && !format.SameTerm(k, "Plura") {vals[k] = settingList(p, k)}}; return out }
```
[[ConceptLines]] [[IsParam]] [[LineKey]] [[Medium]] [[Read]] [[SameTerm]] [[SdictFile]] [[SettingList]]
