```
func (q *Medium) loadState() (string, string, []string) {
t, s, p := "", "", []string(nil)
b, err := arca.Read(q.statePath())
if err != nil {return "", "", nil}
for _, vs := range disp.EpiLines(b) {
	if !isEpiParam(vs) || len(vs) != 3 {continue}
	switch v := vs[2]; vs[0].Text {
	case "Thema": t = v.Text
	case "Seans": s = v.Text
	case "Pendens": if len(v.Items) == 2 {p = []string{v.Items[0].Text, v.Items[1].Text}}}}; return t, s, p }
```
[[EpiLines]] [[IsEpiParam]] [[Medium]] [[Read]] [[StatePath]]
