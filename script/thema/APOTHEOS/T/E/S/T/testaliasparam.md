```
// Синоним концепта — параметр Alias: чтение через синоним, если своего фрейма нет; запись — в свой фрейм
func TestAliasParam(t *testing.T) {
in := disp.New(100, func(string) bool { return true })
env := disp.NewEnv(nil)
var saved []string
in.OnParam = func(frame, param string, pred []format.Value) error {saved = append(saved, frame+"."+param+" : "+format.Canon(pred)); return nil}
for _, c := range []struct{ src, want string }{
	{`X.A : 5 . X.Alias : [ Y Z ]`, "@none"},
	{`Y.A * Z.A`, "25"},
	{`Z.B : 7`, "@none"},
	{`Z.B`, "7"},
	{`X.B`, "@none"},
	{`Y`, "{ A : 5 Alias : [ Y Z ] }"},
	{`W.A`, "@none"},} {
	v, err := in.Run(c.src, env)
	if err != nil || v.String() != c.want {t.Errorf("%s = %v %v, ожидалось %s", c.src, v, err, c.want)}}
if got := strings.Join(saved, "|"); got != "X.A : 5|X.Alias : [ Y Z ]|Z.B : 7" {t.Errorf("запись: %s", got)}
if len(in.Unknown) != 2 {t.Errorf("X.B, W.A — не распознано: %v", in.Unknown)} }
```
[[Canon]] [[New]] [[Newenv]] [[Run]] [[Value]] [[Value-string]]