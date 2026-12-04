```
// Лимит шагов — на одну интерпретацию: после остановленной следующая начинается заново
func TestLimitPerRun(t *testing.T) {
in := disp.New(50, func(string) bool { return false })
env := disp.NewEnv(nil)
in.Run(`Loop : [ @true -> [ Loop ] ]`, env)
if _, err := in.Run(`Loop`, env); err == nil {t.Fatal("цикл должен остановиться")}
v, err := in.Run(`2 + 3`, env)
if err != nil || v.String() != "5" {t.Fatalf("после остановки: %v %v", v, err)} }
```
[[New]] [[Newenv]] [[Run]] [[Value-string]]