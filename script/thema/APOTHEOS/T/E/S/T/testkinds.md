```
// Каждый класс значения и форма терма
func TestKinds(t *testing.T) {
cases := map[string]Kind{
	`123`: Integer, `-7`: Integer, `1.23`: Decimal, `$1.23`: Money, `1.2.3`: Tuple,
	`1..20`: Range, `12x340`: Coord, `#1A2B`: Hex,
	`2021-4-5`: Date, `10:23:45`: Time, `2021-4-5/10:23:45`: Date,
	`2021-4-5/10:23:45-8:00`: Date, `2021-4-5/10:23:45+2:00`: Date,
	`"abc"`: String, `''abc''`: LongString, `<abc>`: Tag, `%abc`: File,
	`abc://`: URL, `ab@cde`: Email, `#"a1b2c"`: Binary16, `##"atbfc"`: Binary64,
	`abc`: Term, `:`: Op, `:abc`: GetTerm, `'abc`: LitTerm,
	`.abc`: Selector, `/abc`: Refinement, `@true`: Literal,
	`abc.def`: Field, `:abc.def`: GetField, `abc/def`: Path,
	`+`: Op, `.`: Op, `/`: Op, `<`: Op, `>=`: Op, `<>`: Op, `->`: Op, `-`: Op,
	`l-n`: Term, `length?`: Term,}
for src, want := range cases {
	v, err := Parse(src)
	if err != nil {t.Errorf("%q: %v", src, err); continue}
	if len(v) != 1 || v[0].Kind != want {t.Errorf("%q: получено %v, ожидалось %v", src, v, want)}} }
```
[[Kind]] [[Parse]]