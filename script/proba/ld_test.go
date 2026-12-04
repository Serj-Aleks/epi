// epi/script/proba/ld_test.go
package proba
import ("testing"; "epi/script/disp")
// BenchmarkLoad: загрузка системных фреймов sdict в контекст — скорость
func BenchmarkLoad(b *testing.B) {for i := 0; i < b.N; i++ {in, env := disp.New(100000, nil), disp.NewEnv(nil); sdictLoad(b, in, env)}}
