```
// Модель: истинный левый слот — правый слот и конец блока; ложный — дальше
func TestModel(t *testing.T) {
expect(t, map[string]string{
	`10 > 3 -> "ok"`:                                 `"ok"`,
	`1 > 3 -> "a" . 2 > 3 -> "b" . "c"`:                `"c"`,
	`1 > 3 -> "a" . 5 > 3 -> "b" . "c"`:                `"b"`,
	`X.A : 2 . X.A > 1 -> [ X.B : 10 . X.B + X.A ]`: "12",
	`X.A : 2 . X.A > 1 -> X.B : 7 . X.B`:            "@none",})
_, _, _, err := runText(t, `5 -> "a"`, 100)
if err == nil || !strings.Contains(err.Error(), "не флаг") {t.Errorf("левый слот не флаг: %v", err)} }
```
[[Expect]] [[Runtext]]