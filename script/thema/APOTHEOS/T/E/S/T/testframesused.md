```
// Фреймы-интерпретаторы: арифметика и логика — разные фреймы
func TestFramesUsed(t *testing.T) {
in := disp.New(100, nil)
for src, want := range map[string]string{
	`2 + 3`:         "arifm",
	`2 > 3`:         "logic",
	`( 2 + 3 ) > 4`: "arifm logic",
	`"a"`:            "",} {
	if _, err := in.Run(src, disp.NewEnv(nil)); err != nil {t.Fatal(err)}
	if got := strings.Join(in.Used, " "); got != want {t.Errorf("%q: %q, ожидалось %q", src, got, want)}} }
```
[[New]] [[Newenv]] [[Run]]