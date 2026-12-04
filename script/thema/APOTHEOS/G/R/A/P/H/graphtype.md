```
// graphType: имя связи графа по значению настройки (без учёта регистра); "" — не связь
func graphType(v string) string {for _, t := range graphTypes {if strings.EqualFold(t, v) {return t}}; return "" }
```
[[Graphtypes]]