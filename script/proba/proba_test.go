// epi/script/proba/proba_test.go
// proba: общие помощники тестов ядра и тест заскриптованных функций — файлы *.epi, строка «[ предикация ] -> ответ»
package proba
import ("fmt"; "io/fs"; "os"; "path/filepath"; "strings"; "testing"; "unicode/utf8"; "epi/script/disp"; "epi/script/format")
// runText: интерпретировать текст; ответы на вопросы системы — по очереди из answers
func runText(t *testing.T, text string, limit int, answers ...bool) (string, *disp.Interp, []string, error) {
t.Helper()
var asked []string
in := disp.New(limit, func(q string) bool {
	asked = append(asked, q)
	if len(answers) == 0 {t.Fatalf("неожиданный вопрос: %s", q)}
	a := answers[0]
	answers = answers[1:]; return a})
v, err := in.Run(text, disp.NewEnv(nil)); return v.String(), in, asked, err }
func expect(t *testing.T, cases map[string]string) {
t.Helper()
for src, want := range cases {
	got, _, _, err := runText(t, src, 100)
	if err != nil || got != want {t.Errorf("%q: %q %v, ожидалось %q", src, got, err, want)}} }
// TestScripta: заскриптованные функции — файлы *.epi папки proba, каждый в своём контексте и со своей пустой папкой данных (scrin); строка «[ предикация ] -> ответ»,
// ответ — канонический текст интерпретации, «mistk "текст"» — ошибка, в сообщении которой есть этот текст,
// «notintrprt "текст"» — не распознано: вопрос «записать?», в котором есть этот текст
func TestScripta(t *testing.T) {
files, _ := filepath.Glob("*.epi")
if len(files) == 0 {t.Fatal("нет файлов *.epi")}
for _, f := range files {
	b, err := os.ReadFile(f)
	if err != nil {t.Fatal(err)}
	in, env := disp.New(10000, nil), disp.NewEnv(nil)
	sdictLoad(t, in, env)
	in.Root = t.TempDir()
	var asked []string
	in.Ask = func(q string) bool {asked = append(asked, q); return false}
	for n, vs := range disp.EpiLines(b) {
		if len(vs) < 3 || vs[0].Kind != format.Array || vs[1].Kind != format.Op || vs[1].Text != "->" {t.Errorf("%s: модель %d не формы «[ предикация ] -> ответ»", f, n+1); continue}
		pred, want := format.Canon(vs[0].Items), vs[2:]
		mark := func(m string) (string, bool) {return want[len(want)-1].Text, len(want) == 2 && want[0].Text == m && want[1].Kind == format.String}
		asked = nil
		v, err := in.Run(pred, env)
		if w, ok := mark("notintrprt"); ok {
			if len(asked) == 0 || !strings.Contains(strings.Join(asked, " "), w) {t.Errorf("%s:%d: %s = %v %v, ждём вопрос «%s», вопросы: %v", f, n+1, pred, v, err, w, asked)}; continue}
		if w, ok := mark("mistk"); ok {
			if err == nil || !strings.Contains(err.Error(), w) {t.Errorf("%s:%d: %s = %v %v, ждём ошибку «%s»", f, n+1, pred, v, err, w)}; continue}
		if err != nil || v.String() != format.Canon(want) {t.Errorf("%s:%d: %s = %v %v, ждём %s", f, n+1, pred, v, err, format.Canon(want))}}}}
// sdictLoad: системные фреймы ../sdict в контекст — модели файла: параметры и тело (LoadFrame), как загрузка тем в infra; копий фреймов в тестах нет
func sdictLoad(t testing.TB, in *disp.Interp, env *disp.Env) {
err := filepath.WalkDir("../sdict", func(p string, d fs.DirEntry, err error) error {
	if err != nil || d.IsDir() || !strings.HasSuffix(p, ".uic") {return err}
	base := strings.TrimSuffix(filepath.Base(p), ".uic")
	r, n := utf8.DecodeRuneInString(base)
	name := strings.ToUpper(string(r)) + base[n:]
	b, err := os.ReadFile(p)
	if err != nil {return err}
	ms, _, err := disp.ReadModels(b)
	if err != nil {return fmt.Errorf("%s: %w", p, err)}
	if err := in.LoadFrame(env, name, ms, nil); err != nil {return fmt.Errorf("%s: %w", p, err)}; return nil})
if err != nil {t.Fatal(err)} }
// BenchmarkConcord: скорость интерпретатора — Verb и Concord из sdict на одном сравнении имён (как темы на графе); go test ./proba -bench Concord
func BenchmarkConcord(b *testing.B) {
in, env := disp.New(100000, nil), disp.NewEnv(nil)
sdictLoad(b, in, env)
b.ResetTimer()
for i := 0; i < b.N; i++ {if _, err := in.Run(`Concord [ [ ( Verb [ "Numerazia-js test" ] ) ] [ [ "glotta" ] [ "lexika" "dict" ] ] 3 ]`, env); err != nil {b.Fatal(err)}} }
