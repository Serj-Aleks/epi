```
// hasTerm: предикация — терм name или блок, где он есть
func hasTerm(pred []format.Value, name string) bool {
for _, v := range pred {
	switch v.Kind {
	case format.Term:
		if format.SameTerm(v.Text, name) {return true}
	case format.Array:
		if hasTerm(v.Items, name) {return true}}}; return false }
```
[[Kind]] [[Sameterm]] [[Value]]