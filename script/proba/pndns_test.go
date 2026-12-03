// epi/script/proba/pndns_test.go
// pndns: снимок машины на вопросе и продолжение после «перезапуска» (новая машина, контекст загружен заново) — тот же ответ, те же вопросы дальше, та же база нераспознанного
package proba
import ("slices"; "testing"; "epi/script/disp"; "epi/script/format")
// TestPendens: на каждом вопросе — снимок и «перезапуск»: продолжение даёт то же, что выполнение без перерыва
func TestPendens(t *testing.T) { pendCheck(t, 100000) }
// TestPendensLimit: вопрос о лимите шагов — тоже на границе записи, снимок и продолжение
func TestPendensLimit(t *testing.T) { pendCheck(t, 40) }
// pendCheck: программа prog над фреймами defs с лимитом limit — без перерыва и с «перезапуском» на каждом вопросе
func pendCheck(t *testing.T, limit int) {
// halt: «перезапуск» — вопрос не получает ответа
type halt struct{}
// defs: фреймы, у которых на каждом уровне вопрос (нераспознанный терм): сравнение для order, замена для vecsl, рекурсия с ( )-аргументом, Ex, recur, препозиция-алиас на фрейм
defs := []string{
	`Lt.In : [ A B ] . Lt : [ Za . Lt.A < Lt.B ]`,
	`Ampla.In : [ M ] . Ampla : [ Zb . ( "<" cnctn Ampla.M ) ]`,
	`Factorialis.In : [ N ] . Factorialis : [ ( Factorialis.N <= 1 ) -> ( Zc . 1 ) . ( Factorialis.N * Factorialis [ ( Factorialis.N - 1 ) ] ) ]`,
	`Summa.In : [ L ] . Summa.Ex : S . Summa : [ Summa.S : 0 . recur { In : Summa.L As : Summa.X Corpus : [ Zd . Summa.S : ( Summa.S + Summa.X ) ] } ]`,
	`Plus.In : [ A B ] . Plus : [ Ze . Plus.A + Plus.B ] . pl : Plus`,
}
// prog: строка, выполнение которой проходит через все записи стека
prog := `P.R : ( reduc [ ( Factorialis [ 4 ] ) ( [ 3 1 2 ] order Lt ) ( "ab" vecsl [ ''[a-z]'' Ampla ] ) ( fixer [ Zf . mistk "x" ] ) ( Summa [ [ 1 2 3 ] ] ) ( 2 pl 3 ) ] ) . Zg . P.R`
// файл темы: записи параметров фреймов верхнего уровня (OnParam) переживают перезапуск — после него они снова в контексте
var file []string
fresh := func(ask func(string) bool) (*disp.Interp, *disp.Env) {
	in, env := disp.New(limit, nil), disp.NewEnv(nil)
	sdictLoad(t, in, env)
	for _, d := range append(append([]string{}, defs...), file...) {if _, err := in.Run(d, env); err != nil {t.Fatalf("%s: %v", d, err)}}
	in.OnParam = func(f, p string, pred []format.Value) error {file = append(file, f+"."+p+" : "+format.Canon(pred)); return nil}
	in.Ask = ask; return in, env}
var qs []string
in, env := fresh(func(q string) bool {qs = append(qs, q); return true})
want, werr := in.Run(prog, env)
if werr != nil {t.Fatalf("без перерыва: %v", werr)}
if len(qs) < 8 {t.Fatalf("вопросов %d — программа не задевает записи: %v", len(qs), qs)}
t.Logf("ответ %s, вопросов %d", want, len(qs))
for n := range qs {
	var inq *disp.Interp
	var envq *disp.Env
	var snap []byte
	k := 0
	file = nil
	inq, envq = fresh(func(q string) bool {
		if k == n {
			b, ok := inq.Snap(envq)
			if !ok {t.Fatalf("вопрос %d «%s»: снимка нет", n, q)}
			snap = b
			panic(halt{})}
		k++; return true})
	func() {
		defer func() {if r := recover(); r != nil {if _, ok := r.(halt); !ok {panic(r)}}}()
		inq.Run(prog, envq)}()
	if snap == nil {t.Fatalf("вопрос %d не задан", n)}
	var asked []string
	inr, envr := fresh(func(q string) bool {asked = append(asked, q); return true})
	if err := inr.Restit(snap, envr); err != nil {t.Fatalf("вопрос %d: %v", n, err)}
	got, err := inr.Contin()
	if err != nil || got.String() != want.String() {t.Errorf("вопрос %d «%s»: %s %v, ожидалось %s", n, qs[n], got, err, want)}
	if !slices.Equal(asked, qs[n:]) {t.Errorf("вопрос %d: после продолжения вопросы\n%v\nожидались\n%v", n, asked, qs[n:])}
	if !slices.Equal(inr.Unknown, in.Unknown) {t.Errorf("вопрос %d: база нераспознанного %v, ожидалась %v", n, inr.Unknown, in.Unknown)}} }
