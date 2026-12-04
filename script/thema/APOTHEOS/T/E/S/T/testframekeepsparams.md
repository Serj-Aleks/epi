```
// Тело фрейма не стирает его параметры (концепт — параметры и импликации)
func TestFrameKeepsParams(t *testing.T) {
in := disp.New(100, func(string) bool { return true })
var body string
in.OnFrame = func(name string, b []format.Value) {body = name + " : " + format.Canon(b)}
v, err := in.Run("F.A : 1 . F : [ F.A < 3 -> [ F.A : ( F.A + 1 ) . F ] ] . F . F.A", disp.NewEnv(nil))
if err != nil || v.String() != "3" {t.Fatalf("F.A = %v %v", v, err)}
if body != "F : F.A < 3 -> [ F.A : ( F.A + 1 ) . F ]" {t.Fatalf("тело: %q", body)} }
```
[[Canon]] [[New]] [[Newenv]] [[Run]] [[Value]] [[Value-string]]