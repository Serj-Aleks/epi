```
// Термы любого алфавита
func TestUnicodeTerms(t *testing.T) {
cases := map[string]Kind{
	`нумерация`: Term, `концепт-1`: Term, `:имя`: GetTerm,
	`'тема`: LitTerm, `тема.концепт`: Field, `λόγος`: Term, `<абв>`: Tag,
	`@истина`: Literal, `/уточнение`: Refinement,}
for src, want := range cases {
	v, err := Parse(src)
	if err != nil || len(v) != 1 || v[0].Kind != want {t.Errorf("%q: %v %v, ожидалось %v", src, v, err, want)}}
if _, err := Parse(`1имя`); err == nil {t.Error("терм не может начинаться с цифры")} }
```
[[Kind]] [[Parse]]