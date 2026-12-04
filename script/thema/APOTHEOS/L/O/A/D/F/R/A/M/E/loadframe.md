```
// LoadFrame: фрейм из моделей в контекст env значениями (FrameVals, RunVals): параметры «Фрейм.Ключ : значение», тело «Фрейм : [ … ]»;
// у параметра-связи (link) — только прямой список
func (in *Interp) LoadFrame(env *Env, frame string, ms []Model, link func(string) bool) error {
keys, vals, body, err := FrameVals(frame, ms)
if err != nil {return err}
colon := format.Value{Kind: format.Op, Text: ":"}
for i, k := range keys {
	v := vals[i]
	if link != nil && link(k) && len(v) > 1 {v = v[:1]}
	if _, err := in.RunVals(append([]format.Value{{Kind: format.Field, Text: frame + "." + k}, colon}, v...), env); err != nil {return err}}
if len(body) == 0 {return nil}
var items []format.Value
for i, p := range body {
	if i > 0 {items = append(items, format.Value{Kind: format.Op, Text: "."})}
	items = append(items, p...)}
_, err = in.RunVals([]format.Value{{Kind: format.Term, Text: frame}, colon, {Kind: format.Array, Items: items}}, env); return err }
```
[[Env]] [[FrameVals]] [[Interp]] [[Kind]] [[Model]] [[RunVals]] [[Value]]
