```
// EpiLines: поток предикаций .epi — предикация на строку, значениями; строка, которую грамматика не читает, — одной строкой (String) с её текстом
func EpiLines(b []byte) [][]format.Value {
var out [][]format.Value
for _, l := range strings.Split(string(b), "\n") {
	if l = strings.TrimSpace(l); l == "" {continue}
	vs, err := format.Parse(l)
	if err != nil || len(vs) == 0 {vs = []format.Value{{Kind: format.String, Text: l}}}
	out = append(out, vs)}; return out }
```
[[Kind]] [[Parse]] [[Value]]