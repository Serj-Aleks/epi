```
// prepOf: интерпретатор символа препозиции и его фрейм — по указателю (строится заново, когда число фреймов меняется; первый фрейм важнее)
func (in *Interp) prepOf(sym string) (Prep, *Frame) {
if in.prepIdx == nil || in.prepN != len(in.Frames) {
	in.prepIdx, in.prepN = map[string]kernRef{}, len(in.Frames)
	for i := len(in.Frames) - 1; i >= 0; i-- {f := in.Frames[i]; for k, p := range f.Kernel {in.prepIdx[k] = kernRef{p, f}}}}
r := in.prepIdx[sym]; return r.p, r.f }
```
[[Frame]] [[Interp]] [[Prep]] [[KernRef]]