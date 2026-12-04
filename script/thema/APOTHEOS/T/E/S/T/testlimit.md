```
// Лимит шагов: по исчерпании — вопрос, продолжать ли
func TestLimit(t *testing.T) {
_, _, asked, err := runText(t, `Loop : [ @true -> [ Loop ] ] . Loop`, 50, true, false)
var st disp.Stopped
if !errors.As(err, &st) || len(asked) != 2 || st.Steps != 100 {t.Fatalf("лимит: %v, вопросов %d", err, len(asked))}
got, _, asked, err := runText(t, "S.I : 0\nC : [ S.I < 30 -> [ S.I : (S.I + 1) . C ] ]\nC\nS.I", 50, true, true, true, true, true, true)
if err != nil || got != "30" || len(asked) == 0 {t.Fatalf("продолжение после лимита: %q %v %d", got, err, len(asked))} }
```
[[Runtext]] [[Stopped]]