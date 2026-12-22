// epi/script/proba/pndns_test.go
// pndns: снимок машины на вопросе — моделями в текст и обратно (как pendens.uic) — и продолжение после «перезапуска» (новая машина, контекст загружен заново) — тот же ответ, те же вопросы дальше, та же база нераспознанного
package proba
import ("slices"; "strconv"; "strings"; "testing"; "epi/script/disp"; "epi/script/format")
// TestPendens: на каждом вопросе — снимок и «перезапуск»: продолжение даёт то же, что выполнение без перерыва
func TestPendens(t *testing.T) { pendCheck(t, 100000, pendDefs(), pendProg, 8) }
// TestPendensLimit: вопрос о лимите шагов — тоже на границе записи, снимок и продолжение
func TestPendensLimit(t *testing.T) { pendCheck(t, 40, pendDefs(), pendProg, 8) }
// TestPendensDeep: вопрос на дне рекурсии глубиной 1000 — моделей снимка больше 5832, индекс длиннее трёх знаков
func TestPendensDeep(t *testing.T) {
defs := []string{`Altus.In : [ N ] . Altus : [ ( Altus.N = 0 ) -> ( Zh . 0 ) . ( 1 + Altus [ ( Altus.N - 1 ) ] ) ]`}
if w := pendCheck(t, 1000000, defs, `P.R : ( Altus [ 1000 ] ) . P.R`, 1); w <= 3 {t.Errorf("индекс снимка — %d знака, ожидалось больше трёх", w)} }
// pendProg: строка, выполнение которой проходит через все записи стека
const pendProg = `P.R : ( reduc [ ( Factorialis [ 4 ] ) ( [ 3 1 2 ] order Lt ) ( "ab" vecsl [ ''[a-z]'' Ampla ] ) ( fixer [ Zf . mistk "x" ] ) ( Summa [ [ 1 2 3 ] ] ) ( 2 pl 3 ) ] ) . Zg . P.R`
// pendDefs: фреймы, у которых на каждом уровне вопрос (нераспознанный терм): сравнение для order, замена для vecsl, рекурсия с ( )-аргументом, Ex, recur, определение препозиции через фрейм
func pendDefs() []string { return []string{
	`Lt.In : [ A B ] . Lt : [ Za . Lt.A < Lt.B ]`,
	`Ampla.In : [ M ] . Ampla : [ Zb . ( "<" cnctn Ampla.M ) ]`,
	`Factorialis.In : [ N ] . Factorialis : [ ( Factorialis.N <= 1 ) -> ( Zc . 1 ) . ( Factorialis.N * Factorialis [ ( Factorialis.N - 1 ) ] ) ]`,
	`Summa.In : [ L ] . Summa.Ex : S . Summa : [ Summa.S : 0 . recur { In : Summa.L As : Summa.X Corpus : [ Zd . Summa.S : ( Summa.S + Summa.X ) ] } ]`,
	`Plus.In : [ A B ] . Plus : [ Ze . Plus.A + Plus.B ] . pl : Plus`} }
// pendCheck: программа prog над фреймами defs с лимитом limit — без перерыва и с «перезапуском» на каждом вопросе (вопросов не меньше minQ); ответ — наибольшая длина индекса снимка
func pendCheck(t *testing.T, limit int, defs []string, prog string, minQ int) int {
// halt: «перезапуск» — вопрос не получает ответа
type halt struct{}
wd := 0
// файл темы: записи параметров фреймов верхнего уровня (OnParam) переживают перезапуск — после него они снова в контексте
var file []string
fresh := func(ask func(string) bool) (*disp.Interp, *disp.Env) {
	in, env := disp.New(limit, nil), disp.NewEnv(nil)
	sdictLoad(t, in, env)
	for _, d := range append(append([]string{}, defs...), file...) {if _, err := in.Run(d, env); err != nil {t.Fatalf("%s: %v", d, err)}}
	in.OnParam = func(f, p string, pred []format.Value) error {file = append(file, f+"."+p+" : "+format.Canon(pred)); return nil}
	in.Ask = ask; return in, env}
// gx: гаусс-индексы — системный фрейм Gindx своей машины (как q.core)
core, cenv := disp.New(100000, nil), disp.NewEnv(nil)
sdictLoad(t, core, cenv)
gx := func(n, w int) (string, error) {
	v, err := core.Run("Gindx { N : "+strconv.Itoa(n)+" W : "+strconv.Itoa(w)+" }", cenv)
	return v.Text, err}
var qs []string
in, env := fresh(func(q string) bool {qs = append(qs, q); return true})
want, werr := in.Run(prog, env)
if werr != nil {t.Fatalf("без перерыва: %v", werr)}
if len(qs) < minQ {t.Fatalf("вопросов %d — программа не задевает записи: %v", len(qs), qs)}
t.Logf("ответ %s, вопросов %d", want, len(qs))
for n := range qs {
	var inq *disp.Interp
	var envq *disp.Env
	var snap []disp.Model
	k := 0
	file = nil
	inq, envq = fresh(func(q string) bool {
		if k == n {
			ms, ok, err := inq.Snap(envq, nil, gx)
			if err != nil || !ok {t.Fatalf("вопрос %d «%s»: снимка нет: %v", n, q, err)}
			back, _, err := disp.ReadModels([]byte(strings.Join(disp.ModelsText(ms, nil), "\n")))
			if err != nil {t.Fatalf("вопрос %d: снимок не читается: %v", n, err)}
			snap, wd = back, max(wd, len(ms[0].G))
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
	if !slices.Equal(inr.Unknown, in.Unknown) {t.Errorf("вопрос %d: база нераспознанного %v, ожидалась %v", n, inr.Unknown, in.Unknown)}}
return wd }
