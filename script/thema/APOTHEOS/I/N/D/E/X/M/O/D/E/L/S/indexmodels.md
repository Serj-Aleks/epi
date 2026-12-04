```
// (q) indexModels: модели без индекса — следующие свободные после наибольшего (Gindx)
func (q *Medium) indexModels(ms []disp.Model) error {
next := 0
for _, m := range ms {
	if m.G == "" {continue}
	v, err := q.core.Invoke("Gindx", []format.Value{{Kind: format.Literal, Text: "@none"}, {Kind: format.String, Text: m.G}}, q.cenv)
	if err != nil {return err}
	if n, ok := intOf(v); ok && n+1 > next {next = n + 1}}
for i := range ms {
	if ms[i].G != "" {continue}
	v, err := q.core.Invoke("Gindx", []format.Value{{Kind: format.Integer, Text: fmt.Sprint(next)}}, q.cenv)
	if err != nil {return err}
	ms[i].G, next = v.Text, next+1}; return nil }
```
[[IntOf]] [[Invoke]] [[Kind]] [[Medium]] [[Model]] [[Value]]
