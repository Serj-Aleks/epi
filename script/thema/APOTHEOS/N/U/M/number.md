```
// number: число как значение — целое или десятичное
func number(f float64, integer bool) format.Value {
if integer && f == math.Trunc(f) && math.Abs(f) < 1<<53 {return format.Value{Kind: format.Integer, Text: strconv.FormatInt(int64(f), 10)}}
s := strconv.FormatFloat(f, 'f', -1, 64)
if !strings.Contains(s, ".") {s += ".0"}; return format.Value{Kind: format.Decimal, Text: s} }
```
[[Kind]] [[Value]]