```
// TestUsedCalled: пометка показывает и фрейм, вызванный из order и vecsl
func TestUsedCalled(t *testing.T) {
for src, want := range map[string]string{
	"Lt.In : [ A B ] . Lt : [ Lt.A < Lt.B ] . [ 3 1 2 ] order Lt": "Lt",
	"Up.In : [ M ] . Up : [ divrg Up.M ] . \"ab\" vecsl [ ''b'' Up ]": "Up"} {
	_, in, _, err := runText(t, src, 100)
	if err != nil || !strings.Contains(strings.Join(in.Used, " "), want) {t.Errorf("%q: пометка %v %v, ждём %s", src, in.Used, err, want)}} }
```
[[RunText]]