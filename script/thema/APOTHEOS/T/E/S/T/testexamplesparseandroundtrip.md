```
func TestExamplesParseAndRoundTrip(t *testing.T) {
for _, src := range append(authorExamples, epiExamples...) {
	v, err := Parse(src)
	if err != nil {t.Errorf("%q: %v", src, err); continue}
	canon := Canon(v)
	rv, err := Parse(canon)
	if err != nil {t.Errorf("канонический текст не читается: %q: %v", canon, err); continue}
	if !same(v, rv) {t.Errorf("обход меняет дерево: %q → %q", src, canon)}
	if Canon(rv) != canon {t.Errorf("канонический текст меняется при повторном обходе: %q", canon)}} }
```
[[Authorexamples]] [[Canon]] [[Epiexamples]] [[Parse]] [[Same]]
