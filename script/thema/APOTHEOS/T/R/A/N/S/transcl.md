```
// transcl: трансклюзии концепта по файлу p — из спутников md, html, json (в стилях и svg их нет) — системный фрейм Includ (без блоков кода, без повторов); не ответил — нет (в журнал)
func (q *Medium) transcl(p string) []string {
var ts []string
for _, t := range []string{"md", "html", "json"} {if b, err := arca.Read(strings.TrimSuffix(p, ".uic") + "." + t); err == nil {ts = append(ts, string(b))}}
if len(ts) == 0 {return nil}
v, err := q.core.Invoke("Includ", []format.Value{strList(ts)}, q.cenv)
if err != nil {log.Printf("Includ: %v", err); return nil}
var ns []string
for _, x := range v.Items {ns = append(ns, x.Text)}; return ns }
```
[[Invoke]] [[Medium]] [[Read]] [[Strlist]] [[Value]]
