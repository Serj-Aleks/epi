```
// TestFrameRoles: роли входа In, позиционный и именованный вызов, умолчания, результат — Ex термином или блоком
func TestFrameRoles(t *testing.T) {
in := disp.New(10000, nil); env := disp.NewEnv(nil); var wrote []string
in.OnParam = func(f, p string, _ []format.Value) error {wrote = append(wrote, f+"."+p); return nil}
for _, c := range []struct{ src, want string }{
	{`Gradus.In : [ Basis Exponens ] . Gradus.Ex : Gradus`, "@none"},
	{`Gradus.Basis : 2 . Gradus.Exponens : 3`, "@none"},
	{`Gradus : [ Gradus.Gradus : 1 . recur { In : Gradus.Exponens As : Gradus.I Corpus : [ Gradus.Gradus : ( Gradus.Gradus * Gradus.Basis ) ] } ]`, "@none"},
	{`Gradus`, "8"},
	{`Gradus { Basis : 2 Exponens : 10 }`, "1024"},
	{`Gradus [ 3 4 ]`, "81"},
	{`Gradus.Basis`, "2"},
	{`Summa.In : [ A B ] . Summa.Ex : [ S D ]`, "@none"},
	{`Summa : [ Summa.S : ( Summa.A + Summa.B ) . Summa.D : ( Summa.A - Summa.B ) ]`, "@none"},
	{`Summa [ 7 2 ]`, "{ S : 9 D : 5 }"},
}{ v, err := in.Run(c.src, env); got := ""; if err == nil {got = format.Canon([]format.Value{v})} else {got = err.Error()}; t.Logf("%s => %s", c.src, got); if c.want != "" && got != c.want {t.Errorf("%s: %s, ждём %s", c.src, got, c.want)}}
if w := strings.Join(wrote, " "); w != "Gradus.In Gradus.Ex Gradus.Basis Gradus.Exponens Summa.In Summa.Ex" {t.Errorf("в файл записано: %s", w)}
if v, _ := in.Run("Gradus.I", env); v.String() != "@none" {t.Errorf("Gradus.I после вызова = %v", v)} }
```
[[Canon]] [[New]] [[Newenv]] [[Run]] [[Value]] [[Value-string]]