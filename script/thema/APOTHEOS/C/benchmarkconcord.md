```
// BenchmarkConcord: скорость интерпретатора — Verb и Concord из sdict на одном сравнении имён (как темы на графе); go test ./proba -bench Concord
func BenchmarkConcord(b *testing.B) {
in, env := disp.New(100000, nil), disp.NewEnv(nil)
sdictLoad(b, in, env)
b.ResetTimer()
for i := 0; i < b.N; i++ {if _, err := in.Run(`Concord [ [ ( Verb [ "Numerazia-js test" ] ) ] [ [ "glotta" ] [ "lexika" "dict" ] ] 3 ]`, env); err != nil {b.Fatal(err)}} }
```
[[NewEnv]] [[New]] [[Run]] [[SdictLoad]]