```
// prepAll: цепочка интерпретаторов символа препозиции — все фреймы, объявившие его, по порядку фреймов (строится заново, когда число фреймов меняется)
func (in *Interp) prepAll(sym string) []kernRef {
if in.prepIdx == nil || in.prepN != len(in.Frames) {
	in.prepIdx, in.prepN = map[string][]kernRef{}, len(in.Frames)
	for _, f := range in.Frames {for k, p := range f.Kernel {in.prepIdx[k] = append(in.prepIdx[k], kernRef{p, f})}}}
return in.prepIdx[sym] }
```
[[Interp]] [[KernRef]]
