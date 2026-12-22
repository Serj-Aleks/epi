```
// Определения препозиций: «имя : препозиция»
func TestPrepDefs(t *testing.T) {
expect(t, map[string]string{
	`plus : + . 2 plus 3`:                 "5",
	`minus : - . minus 4`:                 "-4",
	`plus : + . summa : plus . 2 summa 3`: "5",
	`major : > . 10 major 3 -> "ok"`:       `"ok"`,
	`F.X : (- 5) . F.X`:                   "-5",
	`plus : + . plus : - . 7 plus 2`:      "5",})
_, in, _, err := runText(t, `pow : foo . 2 pow 3`, 100, true)
if err != nil || len(in.Unknown) != 1 || in.Unknown[0] != "2 pow 3" {t.Errorf("определение без интерпретатора: %v %v", in.Unknown, err)} }
```
[[Expect]] [[RunText]]