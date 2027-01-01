```
// спутники концепта — файлы рядом с ним: то же имя, другое расширение (md, json, svg, css, xml, html, txt)
// Content — тип спутника по умолчанию (md); карточка концепта, включения {{ }}; union дописывает в md главного трансклюзии и ссылки — сами спутники не сливаются
// satFile: файл спутника ext концепта name; "" — концепта нет или тип не спутника
func (q *Medium) satFile(name, ext string, sys bool) string {
p := q.pathOf(name, sys)
if p == "" || !format.Has(satTypes, ext) {return ""}; return strings.TrimSuffix(p, ".uic") + "." + ext }
```
[[Has]] [[Medium]] [[PathOf]] [[SatTypes]]