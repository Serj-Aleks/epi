```
// Параметры фрейма: «Фрейм.Параметр»; параметров вне фрейма нет; «Фрейм.Параметр :» — пустое значение
func TestParams(t *testing.T) {
expect(t, map[string]string{
	`X.A : 5 . X.A * X.A`:                        "25",
	`X.A : 5 . X.B : 7 . X`:                      "{ A : 5 B : 7 }",
	`X.A : 2 . X.B : X.A * 3 . X.A : 10 . X.B`:   "30",
	`X.A : 2 . X.B : (X.A * 3) . X.A : 10 . X.B`: "6",
	`Q.A : 2 . Q.A > 1 -> "ok"`:                   `"ok"`,})
for src, rec := range map[string]string{
	`X : 5`:         "X : 5",
	`X.B`:           "X.B",
	`X.A : 1 . X.B`: "X.B",
	`x.A : 1`:       "x.A : 1",
	`X.a : 1`:       "X.a : 1",} {
	_, in, _, err := runText(t, src, 100, true)
	if err != nil || len(in.Unknown) != 1 || in.Unknown[0] != rec {t.Errorf("%q: записано %q, ошибка %v", src, in.Unknown, err)}}
if _, in, _, err := runText(t, `X.A : 5 . X.A :`, 100, true); err != nil || len(in.Unknown) != 0 {t.Errorf("«X.A :» — пустое значение: записано %q, ошибка %v", in.Unknown, err)} }
```
[[Expect]] [[Runtext]]