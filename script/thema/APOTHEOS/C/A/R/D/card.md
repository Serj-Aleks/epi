```
// card: карточка концепта — имя, картинка, цвет, тип по умолчанию, спутники (нет — пустой список), строки-параметры, модели тела (SlotRows: g, l, r) и индекс новой модели (next), место (Locus), есть ли тело (corpus — линза E), системный ли (sdict — только чтение), ошибки последней сборки epic в коде концепта (errors)
func (q *Medium) card(name string, sys bool) map[string]any {
p := q.pathOf(name, sys)
if p == "" {return map[string]any{"found": false}}
sats := []string{}
for _, t := range satTypes {if exists(strings.TrimSuffix(p, ".uic") + "." + t) {sats = append(sats, t)}}
ct := strings.ToLower(setting(p, "Content"))
if ct == "" {ct = "md"}
lines, models := []string{}, []map[string]string{}
ms, legacy, _ := readModelsAt(p)
lines = append(append(lines, q.withInverse(conceptName(p, ""), disp.ParamLines(ms), q.inSdict(p))...), legacy...)
for _, m := range disp.SlotRows(ms) {models = append(models, map[string]string{"g": m.G, "l": m.L, "r": m.R})}
next := append(append([]disp.Model{}, ms...), disp.Model{})
_ = q.indexModels(next)
_, cm := disp.CorpusOf(ms)
c := map[string]any{"found": true, "name": q.sdictName(p), "content": ct, "sats": sats, "lines": lines, "models": models, "next": next[len(next)-1].G, "color": setting(p, "Color"), "locus": q.locus(p), "corpus": cm != nil, "system": q.inSdict(p)}
if e := q.epicErr[strings.ToLower(conceptName(p, ""))]; len(e) > 0 && !sys {c["errors"] = e}
if q.iconFile(name, sys) != "" {c["icon"] = "/api/icon?name=" + name; if sys {c["icon"] = "/api/icon?sys=1&name=" + name}}; return c }
```
[[ConceptName]] [[CorpusOf]] [[Exists]] [[IconFile]] [[IndexModels]] [[InSdict]] [[Locus]] [[Medium]] [[Model]] [[ParamLines]] [[PathOf]] [[ReadModelsAt]] [[SatTypes]] [[SdictName]] [[Setting]] [[SlotRows]] [[WithInverse]]