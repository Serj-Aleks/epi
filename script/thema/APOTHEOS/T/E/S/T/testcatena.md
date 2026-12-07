```
// Динамическая диспетчеризация: препозицию интерпретирует цепочка фреймов, объявивших её; отвечает первый, принявший операнды; не принял никто — нераспознанное
func TestCatena(t *testing.T) {
kind := func(k format.Kind, out string) disp.Prep {return func(a, b *format.Value) (format.Value, bool) {
	if a == nil || a.Kind != k || b.Kind != k {return format.Value{}, false}
	return format.Value{Kind: format.String, Text: out}, true}}
for src, want := range map[string][2]string{`2 duo 3`: {`"numerus"`, "numer"}, `"a" duo "b"`: {`"textus"`, "textu"}} {
	in := disp.New(100, nil)
	in.Frames = append(in.Frames, &disp.Frame{Name: "numer", Kernel: map[string]disp.Prep{"duo": kind(format.Integer, "numerus")}}, &disp.Frame{Name: "textu", Kernel: map[string]disp.Prep{"duo": kind(format.String, "textus")}})
	v, err := in.Run(src, disp.NewEnv(nil))
	if err != nil || v.String() != want[0] || strings.Join(in.Used, " ") != want[1] {t.Errorf("%q: %v %v, фреймы %v", src, v, err, in.Used)}}
var asked []string
in := disp.New(100, func(q string) bool {asked = append(asked, q); return false})
in.Frames = append(in.Frames, &disp.Frame{Name: "numer", Kernel: map[string]disp.Prep{"duo": kind(format.Integer, "numerus")}}, &disp.Frame{Name: "textu", Kernel: map[string]disp.Prep{"duo": kind(format.String, "textus")}})
in.Run(`2 duo "b"`, disp.NewEnv(nil))
if len(asked) != 1 || !strings.Contains(asked[0], "numer, textu") {t.Errorf("никто не принял: вопросы %q", asked)} }
```
[[Frame]] [[Kind]] [[New]] [[NewEnv]] [[Prep]] [[Run]] [[Value]] [[Value-String]]
