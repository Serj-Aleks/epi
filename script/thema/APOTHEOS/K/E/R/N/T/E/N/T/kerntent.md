```
// kernTent: интерпретаторы ядра kc по порядку на значениях vs (одно — препозиция в начале); ok — первый принявший (в Used);
// отказ с причиной (RawErr) — ошибка, перебор не продолжается
func (in *Interp) kernTent(kc []kernRef, vs []format.Value) (format.Value, bool, error) {
k := len(in.vals)
in.vals = append(in.vals, vs...)
defer func() {in.vals = in.vals[:k]}()
for _, r := range kc {
	var v format.Value
	var ok bool
	if len(vs) == 1 {v, ok = r.p(nil, &in.vals[k])} else {v, ok = r.p(&in.vals[k], &in.vals[k+1])}
	if ok {in.use(r.f); return v, true, nil}
	if err := in.RawErr; err != nil {in.RawErr = nil; return none, false, err}}; return none, false, nil }
```
[[Interp]] [[KernRef]] [[None]] [[Use]] [[Value]]
