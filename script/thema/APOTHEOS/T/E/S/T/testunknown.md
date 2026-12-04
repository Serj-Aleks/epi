```
// Нераспознанная предикация — не ошибка: вопрос и запись в базу
func TestUnknown(t *testing.T) {
cases := map[string]string{
	`7 // 2.5`:                  "7 // 2.5",   // // и % — только для целых
	`7 foo 2`:                   "7 foo 2",    // нет интерпретатора препозиции-терма
	`"a" + 1`:                   `"a" + 1`,    // нет интерпретации для таких аргументов
	`Frobnicate`:                "Frobnicate", // имя не определено
	`1 +`:                       "1 +",        // препозиция в конце
	`1 + 2 + 3`:                 "1 + 2 + 3",  // две препозиции в слоте
	`1 / 0`:                     "1 / 0",
	`print`:                     "print",     // препозиция без операнда
	`x : 5`:                     "x : 5",     // препозиция определяется алиасом или фреймом
	`dupla : [ X ] . 1 dupla 2`: "1 dupla 2", // фрейм-препозиция — только в начале
	`'ok`:                       "'ok",} // терм как значение — строкой: "ok" (27.11.2026)
for src, rec := range cases {
	_, in, asked, err := runText(t, src, 100, true)
	if err != nil || len(asked) != 1 || len(in.Unknown) != 1 || in.Unknown[0] != rec {t.Errorf("%q: записано %q, вопросы %q, ошибка %v", src, in.Unknown, asked, err)}}
got, in, _, err := runText(t, `7 // 2 . 3 + 4`, 100, false)
if err != nil || len(in.Unknown) != 0 || got != "7" {t.Errorf("отказ от записи, интерпретация продолжается: %q %v %v", got, in.Unknown, err)} }
```
[[Runtext]]