```
// exmplFrame: фрейм exmpl; S analg P — вся строка подходит под шаблон (флаг); S total P — все вхождения, каждое — список [ вхождение группа … ], нет — []; vecsl — в vecsl
func exmplFrame() *Frame {
k := map[string]Prep{
	"analg": func(a, b *format.Value) (format.Value, bool) {
		s, ok := text(a)
		p, okb := text(b)
		if !ok || !okb {return none, false}
		whole, okw := compiled(`^(?:` + p + `)$`)
		if !okw {return none, false}; return flag(whole.MatchString(s)), true},
	"total": func(a, b *format.Value) (format.Value, bool) {
		s, ok := text(a)
		re, okb := pattern(b)
		if !ok || !okb {return none, false}
		out := format.Value{Kind: format.Array, Items: []format.Value{}}
		for _, m := range re.FindAllStringSubmatch(s, -1) {out.Items = append(out.Items, strs(m))}; return out, true},
	"vecsl": func(a, b *format.Value) (format.Value, bool) {return none, false},}
return &Frame{Name: "exmpl", Kernel: k} }
```
[[Compiled]] [[Flag]] [[Frame]] [[Kind]] [[None]] [[Pattern]] [[Prep]] [[Strs]] [[Text]] [[Value]]
