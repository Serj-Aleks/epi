```
// TestUsedActive: в пометке — и заскриптованный фрейм: по имени, вызовом и через определение препозиции
func TestUsedActive(t *testing.T) {
in := disp.New(10000, nil); env := disp.NewEnv(nil)
in.Run("Maximum.In : [ A B ] . Maximum : [ ( Maximum.A >= Maximum.B ) -> Maximum.A . Maximum.B ] . max : Maximum . maximus : max", env)
for _, c := range []struct{ src, want string }{{"7 max 3", "Maximum logic"}, {"4 maximus 5", "Maximum logic"}, {"Maximum [ 1 2 ]", "Maximum logic"}, {"( 1 + 2 ) max 4", "arifm Maximum logic"}} {
	in.Used = nil
	if _, err := in.Run(c.src, env); err != nil || strings.Join(in.Used, " ") != c.want {t.Errorf("%s: %v %v, ждём %s", c.src, in.Used, err, c.want)}}}
```
[[New]] [[Newenv]] [[Run]]