```
// match: образец pat против значений vs с перебором длины последовательностей; bind — связанные роли
func match(pat, vs []format.Value, bind map[string][]format.Value, role func(format.Value) (string, bool, bool)) bool {
if len(pat) == 0 {return len(vs) == 0}
p := pat[0]
if k, seq, ok := role(p); ok {
	if got, done := bind[k]; done {
		if len(got) > len(vs) || !aequa(got, vs[:len(got)]) {return false}; return match(pat[1:], vs[len(got):], bind, role)}
	lo, hi := 1, 1
	if seq {lo, hi = 0, len(vs)}
	for n := lo; n <= hi && n <= len(vs); n++ {
		bind[k] = vs[:n]
		if match(pat[1:], vs[n:], bind, role) {return true}}
	delete(bind, k); return false}
if len(vs) == 0 {return false}
v := vs[0]
switch p.Kind {
case format.Array, format.Object, format.Expr:
	if v.Kind != p.Kind {return false}
	saved := map[string][]format.Value{}
	for k, x := range bind {saved[k] = x}
	if !match(p.Items, v.Items, bind, role) {for k := range bind {if _, ok := saved[k]; !ok {delete(bind, k)}}; return false}
default:
	if !aequa([]format.Value{p}, []format.Value{v}) {return false}}
return match(pat[1:], vs[1:], bind, role) }
```
[[Aequa]] [[Kind]] [[Value]]