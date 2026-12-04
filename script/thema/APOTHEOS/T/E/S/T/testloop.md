```
// Цикл — фрейм, применяющий сам себя; « : » связывает, ( ) вычисляет сейчас
func TestLoop(t *testing.T) {
src := "C.I : 0\nC.Sum : 0\nCount : [\n    C.I < 10 -> [ C.I : (C.I + 1) . C.Sum : (C.Sum + C.I) . Count ]\n]\nCount\nC.Sum"
got, _, _, err := runText(t, src, 1000)
if err != nil || got != "55" {t.Fatalf("цикл: %q %v", got, err)} }
```
[[Runtext]]