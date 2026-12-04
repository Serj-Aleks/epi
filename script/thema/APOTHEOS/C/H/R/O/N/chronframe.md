```
// chronFrame: фрейм chron
func chronFrame() *Frame {
return &Frame{Name: "chron", Kernel: map[string]Prep{"nun": func(a, b *format.Value) (format.Value, bool) {
	if a != nil || b == nil || b.Kind != format.Integer {return none, false}
	n, _, ok := num(b)
	if !ok {return none, false}
	return format.Value{Kind: format.Date, Text: dateText(Nun().AddDate(0, 0, int(n)))}, true}}} }
```
[[DateText]] [[Frame]] [[Kind]] [[None]] [[Num]] [[Nun]] [[Prep]] [[Value]]
