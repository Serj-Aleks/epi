```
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
```
[[Canon]] [[Contin]] [[Env]] [[Interp]] [[Model]] [[ModelsText]] [[New]] [[NewEnv]] [[ReadModels]] [[Restit]] [[Run]] [[SdictLoad]] [[Snap]] [[Value]] [[Value-string]]