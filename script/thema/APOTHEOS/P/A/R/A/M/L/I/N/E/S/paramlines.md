```
// ParamLines: модели вне тела строками «Имя : значение»; в слоте несколько имён без препозиции — список [ … ]
func ParamLines(ms []Model) []string {
var out []string
for _, m := range outerModels(ms) {_, r, _ := m.slots(); out = append(out, strings.TrimRight(m.L+" : "+listSlot(m.R, r), " "))}; return out }
```
[[ListSlot]] [[Model]] [[OuterModels]] [[Slots]]
