```
// flat: значения без строк файла (segments не делит по ним, Canon не переносит)
func flat(vs []format.Value) []format.Value {
if vs == nil {return nil}
out := make([]format.Value, len(vs))
for i, v := range vs {v.Line, v.End, v.Items = 0, 0, flat(v.Items); out[i] = v}; return out }
```
[[Value]]
