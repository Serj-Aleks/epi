```
// roleNames: имена из параметра key фрейма — блок терминов или один термин (In, Ex)
func roleNames(b *binding, key string) []string {
pb := b.params.held(format.Key(key))
if pb == nil {return nil}
var out []string
for _, v := range pb.pred {
	if v.Kind == format.Term {out = append(out, v.Text)}
	if v.Kind == format.Array {for _, t := range v.Items {if t.Kind == format.Term {out = append(out, t.Text)}}}}; return out }
```
[[Binding]] [[Held]] [[Key]] [[Kind]]
