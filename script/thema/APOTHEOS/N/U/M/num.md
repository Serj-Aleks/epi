```
// num: значение, целое ли, число ли
func num(v *format.Value) (float64, bool, bool) {
	if v == nil {return 0, false, false}
	switch v.Kind {
	case format.Integer:
		n, err := strconv.ParseInt(v.Text, 10, 64); return float64(n), true, err == nil
	case format.Decimal:
		f, err := strconv.ParseFloat(v.Text, 64); return f, false, err == nil}; return 0, false, false}
```
[[Kind]] [[Value]]