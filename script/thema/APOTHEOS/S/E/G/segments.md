```
// segments: последовательность на предикации — граница « . » или перевод строки, пустые части пропускаются
func segments(vs []format.Value) [][]format.Value {
var segs [][]format.Value
start := 0
cut := func(end int) {if end > start {segs = append(segs, vs[start:end])}}
for i, v := range vs {
	switch {
	case v.Kind == format.Op && v.Text == ".":
		cut(i)
		start = i + 1
	case i > start && v.Line > vs[i-1].End && vs[i-1].End > 0:
		cut(i)
		start = i}}
cut(len(vs)); return segs }
```
[[Kind]] [[Value]]