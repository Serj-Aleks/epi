```
// kernAt: kern, значение — в out
func (in *Interp) kernAt(n *prepNode, a *format.Value, out *format.Value) error {
v, err := in.kern(n, a, *out); *out = v; return err }
```
[[Interp]] [[Kern]] [[PrepNode]] [[Value]]