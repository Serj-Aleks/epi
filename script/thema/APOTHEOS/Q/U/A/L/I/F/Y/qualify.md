```
// qualify: короткое имя своего фрейма — полное «Фрейм.Имя»; имя перед [ ] или { } — вызов фрейма, ключ объекта — не имя
func qualify(vs []format.Value, own map[string]bool, frame string, obj bool) []format.Value {
out := make([]format.Value, len(vs))
for i, v := range vs {
	call := i+1 < len(vs) && (vs[i+1].Kind == format.Array || vs[i+1].Kind == format.Object)
	key := obj && i+1 < len(vs) && vs[i+1].Kind == format.Op && vs[i+1].Text == ":"
	switch {
	case v.Kind == format.Term && own[format.Key(v.Text)] && !call && !key: v.Kind, v.Text = format.Field, frame+"."+v.Text
	case v.Kind == format.Array || v.Kind == format.Expr || v.Kind == format.Object: v.Items = qualify(v.Items, own, frame, v.Kind == format.Object)}
	out[i] = v}; return out }
```
[[Key]] [[Kind]] [[Value]]
