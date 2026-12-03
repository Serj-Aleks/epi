package proba
import ("testing"; "epi/script/disp")
func BenchmarkLoad(b *testing.B) {for i := 0; i < b.N; i++ {in, env := disp.New(100000, nil), disp.NewEnv(nil); sdictLoad(b, in, env)}}
