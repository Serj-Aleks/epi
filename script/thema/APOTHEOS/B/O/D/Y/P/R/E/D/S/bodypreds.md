```
// BodyPreds: тело фрейма предикациями-текстом (bodyVals) — для линзы
func BodyPreds(frame string, ms []Model) ([]string, error) {
vs, err := bodyVals(frame, ms, ownNames(ms))
var out []string
for _, v := range vs {out = append(out, format.Canon(v))}; return out, err }
```
[[BodyVals]] [[Canon]] [[Model]] [[OwnNames]]
